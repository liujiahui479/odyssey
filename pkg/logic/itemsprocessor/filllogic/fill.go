package filllogic

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/turbo/reflect_log"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/google/uuid"
	"github.com/spf13/cast"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/crypto"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type filler struct {
	trackInfo       *options.TrackOptions
	kafka           kafka.Producer
	virtualZone     bool
	isDev           bool
	trackFieldsPath map[string]map[string]string
	edFieldsPath    map[string]map[string]string
}

func NewFiller(tk *options.TrackOptions, kp kafka.Producer, virtualZone, isDev bool) (*filler, error) {
	logField := config.GetString("track_fields_epath", "")
	trackFieldsPath := make(map[string]map[string]string)
	if err := json.Unmarshal([]byte(logField), &trackFieldsPath); err != nil {
		log.Errorf(context.Background(), "log config map json unmarshal failed, Error:%v", err)
		return nil, err
	}

	logField = config.GetString("ed_fields_epath", "")
	edFieldsPath := make(map[string]map[string]string)
	if err := json.Unmarshal([]byte(logField), &edFieldsPath); err != nil {
		log.Errorf(context.Background(), "log config map json unmarshal failed, Error:%v", err)
		return nil, err
	}

	return &filler{
		trackInfo:       tk,
		kafka:           kp,
		virtualZone:     virtualZone,
		isDev:           isDev,
		trackFieldsPath: trackFieldsPath,
		edFieldsPath:    edFieldsPath,
	}, nil
}

func (f *filler) Prepare() error { return nil }

func (f *filler) Destroy() error { return nil }

type itemInfo struct {
	item      *macro.Item
	ci        *model.CreativeInfo
	pi        *model.PromotionInfo
	itemCtx   *model.ItemContext
	modelCtx  *model.Context
	bt        *baseTrack
	sessionID string
	index     int
}

func reformUnitExpName() bool {
	ReformUnit := "odysseus-reform"
	unitName := os.Getenv("ZHIHU_UNIT_NAME")
	return strings.HasPrefix(unitName, ReformUnit)
}

func (f *filler) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) (macro.ItemList, error) {
	rCtx, _ := model.GetContext(ctx)
	bt := newBaseTrack(rCtx)
	packageLen := len(items)
	if packageLen > model.ZocaCnt {
		packageLen = model.ZocaCnt
	}

	flag := "base"
	if reformUnitExpName() {
		flag = "refrom"
	}
	pluginCount := 0
	for index := 0; index < packageLen; index++ {
		itemCtx, _ := model.GetItemContext(items[index])

		if itemCtx.SelectedPluginID != "" {
			pluginCount++
		}

		env.GF().EachCount(int64(itemCtx.ECPM*10000), "odyssey.fillcp.items.%s.ecpm", flag)
		env.GF().EachCount(int64(itemCtx.BidPrice*10000), "odyssey.fillcp.items.%s.bidprice", flag)
		env.GF().EachCount(int64(itemCtx.Allowance*10000), "odyssey.fillcp.items.%s.allowance", flag)
		env.GF().EachCount(int64(itemCtx.FinalScore*10000), "odyssey.fillcp.items.%s.finalscore", flag)
		env.GF().EachCount(int64(itemCtx.PredictCTR*10000), "odyssey.fillcp.items.%s.ctr", flag)
		env.GF().EachCount(int64(itemCtx.PredictCVR*10000), "odyssey.fillcp.items.%s.cvr", flag)
		env.GF().EachCount(int64(itemCtx.BidBoostFactor*10000), "odyssey.fillcp.items.%s.bidfactor", flag)
		env.GF().EachCount(int64(itemCtx.EcpmBoost*10000), "odyssey.fillcp.items.%s.ecpmboost", flag)
		iti := &itemInfo{
			item:     items[index],
			ci:       model.GetCP(items[index]).CI,
			pi:       model.GetCP(items[index]).PI,
			itemCtx:  itemCtx,
			modelCtx: rCtx,
			index:    index,
			bt:       bt,
		}
		result := f.packageContent(ctx, user, iti, index)
		if result == nil {
			continue
		}
		itemCtx.PromotionContent = result
	}

	env.GF().Timing(time.Duration(items.Len())*time.Millisecond, "odyssey.fillcp.items.%s.len", flag)
	if items.Len() == 0 {
		env.GF().Increament("odyssey.fillcp.items.%s.empty.count", flag)
	}

	if pluginCount > 0 {
		env.GF().Increament(metrics.Prefix + ".fill.hasPluginCreative")
		statsd.TimeInMilliseconds(metrics.Prefix+".fill.pluginCreativeCount", float64(pluginCount))
	}

	if f.isDev {
		for i, item := range items {
			fmt.Printf("========= fill logic item number: %v, contentID: %v, contentType: %v, creativeID: %v\n", i, item.ContentID(), item.ContentType(), item.CreativeID())
		}
	}

	return items, nil
}

func (f *filler) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) (macro.ItemList, error) {
	return nil, errors.New("fallback not implemented")
}

func (f *filler) packageContent(ctx *macro.Context, user *macro.User, info *itemInfo, ark int) *odysseus.PromotionContent {
	info.sessionID = uuid.New().String()
	result := &odysseus.PromotionContent{
		ContentType:  odysseus.ContentType(info.item.ContentType()),
		ContentId:    info.item.ContentID(),
		IndustryId:   info.pi.UserIndustryID,
		OcpxGoal:     info.pi.OcpxGoal,
		CostType:     int32(info.pi.CostType),
		AdvertiserId: info.pi.AdvertiserID,
		QuestionId:   info.ci.QuestionID,
		BidPrice:     int64(info.itemCtx.BidPrice),
		Price:        info.itemCtx.Cost,
		HistoryCtr:   info.itemCtx.PredictCTR,
		PvId:         info.sessionID,
		Ecpm:         info.itemCtx.ECPM,
		Priority:     currencyPriority,
		Allowance:    info.itemCtx.Allowance,
		OcpxType:     odysseus.OcpxType(info.pi.OcpxType),
		OcpxPrice:    info.pi.OcpxPrice,
		AuthorId:     info.item.AuthorID(),
		Strategy: map[string]float64{
			"STRATEGY0": info.itemCtx.FinalScore,
		},
		BusinessExtra: f.businessExtra(info),
	}
	if len(info.item.RecallType()) > 0 {
		result.RecallType = odysseus.SearchRecallType(info.item.RecallType()[0])
	}
	ei := f.packageExtra(ctx, user, info, ark)
	var sj string
	if ei != nil {
		if b, err := json.Marshal(ei); err == nil {
			sj = string(b)
		}
		result.EndpointTrack = ei.EndPointTrack
		result.CreativeId = info.ci.CreativeID
	}
	result.Extra = sj

	transmission := &odysseus.RespZocaTransmission{
		TrafficSource: odysseus.TrafficSource(info.pi.TrafficSource),
	}
	if material := info.itemCtx.SelectedMaterial; material != nil {
		transmission.MaterialGroupId = material.GroupID
		transmission.TitleId = material.TitleID
		transmission.DescId = material.DescID
		transmission.ImageId = material.ImageID
	}
	result.RespTransmission = &odysseus.RespTransmission{RespZocaTransmission: transmission}

	if info.itemCtx.Allowance > 0.0 {
		result.Price = info.itemCtx.ECPM / info.itemCtx.PredictCTR
	}

	if pluginID := info.itemCtx.SelectedPluginID; pluginID != "" {
		if val, err := strconv.ParseInt(pluginID, 10, 64); err == nil {
			result.PluginId = val
		}
	}

	return result
}

func (f *filler) businessExtra(info *itemInfo) string {
	if info == nil || info.pi == nil {
		return ""
	}
	extra := map[string]string{
		"advertiser_id": cast.ToString(info.pi.AdvertiserID),
		"ocpx_goal":     cast.ToString(info.pi.OcpxGoal),
		"ocpx_status":   cast.ToString(info.pi.OcpxType),
		"product_id":    cast.ToString(info.pi.ProductID),
		"product_name":  info.pi.ProductName,
	}
	extraByte, _ := json.Marshal(extra)
	return string(extraByte)
}

func (f *filler) packageExtra(ctx *macro.Context, user *macro.User, info *itemInfo, ark int) *extraInfo {
	sign := uuid.New().String()
	dl := newDeliverLog(ctx, info, sign, ark, f.virtualZone, f.isDev)

	info.item.SetString("precise_serving_level", dl.PreciseServingLevel)
	info.item.SetString("virtual_zone_id", dl.VirtualZoneID)

	var ed, oTrack, iTrack, bidTrack string
	ed = f.packageED(ctx, user, info.item)
	info.item.SetString("ed", ed)
	track := f.packageTrack(ctx, user, info.item)
	oTrack, iTrack, bidTrack = f.trackInfo.GetTrackURL()+track, f.trackInfo.GetHaproxy()+track, f.trackInfo.GetBidHaproxy()+track

	extraParams := &tracksExtraParam{
		adID:            info.pi.AdID,
		zoneID:          model.ZoneID,
		scheme:          f.trackInfo.GetCallbackURL(),
		campaignID:      info.pi.CampID,
		advertiserID:    info.pi.AdvertiserID,
		contentID:       info.ci.ContentID,
		contentType:     model.ConvertContentTypeToStr(info.ci.ContentType),
		serviceProvider: info.pi.ServiceProvider,
	}
	extra := &extraInfo{
		ID:               dl.CreativeID,
		ViewTracks:       f.generateViewTracks(info, extraParams, oTrack+model.EncryptView, ed),
		ViewXTracks:      f.generateViewXTracks(info, extraParams, oTrack+model.EncryptViewX, oTrack+model.EncryptValidTouch, ed),
		ClickTracks:      f.generateClickTracks(info, extraParams, oTrack+model.EncryptClick, ed),
		DeliverXTracks:   []string{iTrack + model.EncryptDeliverX},
		ImpressionTracks: []string{oTrack + model.EncryptImpression},
		ConversionTracks: []string{oTrack + model.EncryptConversion},
		VideoTracks:      []string{oTrack + model.EncryptVideoPlay},
		Sign:             sign,
		ActivityInfo:     info.ci.ActivityInfo,
		Parameters:       f.urlEncode(dl, ed),
		IsCard:           true,
		ZocaServingLevel: info.itemCtx.ZocaServingLevel,
		EndPointTrack:    bidTrack + model.EncryptFeedInfo + "&rki=__RANK__INFO__&fri=__FILTER__INFO__&fin=1",
		RankFR:           info.itemCtx.PredictFR,
		AdBidPrice:       info.pi.BidPrice,
		StrategyBidPrice: info.itemCtx.OcpcBidPrice,
		RankECPM:         info.itemCtx.ECPM,
		BudgetFactor:     info.itemCtx.BF,
	}

	if model.IsLowBudgetChannel(info.modelCtx.Channel.LowBudget) && info.pi.PreciseServingLevel != 0 && info.pi.PreciseServingLevel != 4 {
		extra.PreciseServingLevel = info.pi.PreciseServingLevel
	}

	if rt := info.itemCtx.RecruitTracks; rt != nil {
		extra.ImpressionTracks = append(extra.ImpressionTracks, rt.ImpressionTracks...)
		extra.ViewTracks = append(extra.ViewTracks, rt.ViewTracks...)
		extra.ViewXTracks = append(extra.ViewXTracks, rt.ViewXTracks...)
		extra.ClickTracks = append(extra.ClickTracks, rt.ClickTracks...)
		extra.ConversionTracks = append(extra.ConversionTracks, rt.ConversionTracks...)
		extra.VideoTracks = append(extra.VideoTracks, rt.VideoTracks...)
	}

	return extra
}

func (f *filler) packageED(ctx *macro.Context, user *macro.User, item *macro.Item) string {
	edMap := f.packageTrackEDMap(ctx, user, item, f.edFieldsPath)

	edURL := mapToURL(edMap)

	en, err := crypto.XorEncrypt([]byte(edURL), []byte(f.trackInfo.GetPubKey()), f.trackInfo.GetCrcLen())
	if err != nil {
		log.Errorf(context.Background(), "XorEncrypt %s failed, Error:%v", edURL, err)
	}
	return base64.URLEncoding.EncodeToString(en)
}

func (f *filler) packageTrack(ctx *macro.Context, user *macro.User, item *macro.Item) string {

	trackMap := f.packageTrackEDMap(ctx, user, item, f.trackFieldsPath)

	trackURL := mapToURL(trackMap)

	us, err := url.QueryUnescape(trackURL)
	if err != nil {
		us = trackURL
	}
	return us + "&at="
}

func mapToURL(m map[string]string) string {
	ret := ""
	if len(m) == 0 {
		return ret
	}
	for key, val := range m {
		ret += "&" + key + "=" + url.QueryEscape(val)
	}
	return ret[1:]
}

func (f *filler) packageTrackEDMap(ctx *macro.Context, user *macro.User, item *macro.Item, fields map[string]map[string]string) map[string]string {
	d := make(map[string]string, 256)
	reflect_log.NewReflectCache(ctx).BuildString(fields["ctx"], d)
	reflect_log.NewReflectCache(user).BuildString(fields["user"], d)
	reflect_log.NewReflectCache(item).BuildString(fields["item"], d)
	return d
}

func (f *filler) packageTrackEncrypt(dl *model.LogInfo) (oTrack, iTrack, bidTrack, ed string) {
	var encrypt, tk bytes.Buffer
	v := reflect.ValueOf(dl).Elem()
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		tags := strings.Split(field.Tag.Get("utag"), ",")
		lt := len(tags)
		switch {
		case len(tags) == 0 || (len(tags) > 0 && tags[0] == ""):
			continue
		case lt > 1 && tags[1] == "encrypt":
			encrypt.WriteString(tags[0])
			encrypt.WriteByte('=')
			encrypt.WriteString(v.Field(i).String())
			encrypt.WriteByte('&')
		default:
			tk.WriteString(tags[0])
			tk.WriteByte('=')
			tk.WriteString(v.Field(i).String())
			tk.WriteByte('&')
		}
	}
	if encrypt.Len() > 0 {
		if en, err := crypto.XorEncrypt(encrypt.Bytes()[0:encrypt.Len()-1], []byte(f.trackInfo.GetPubKey()), f.trackInfo.GetCrcLen()); err == nil {
			tk.WriteString("ed=")
			ed = base64.URLEncoding.EncodeToString(en)
			tk.WriteString(ed)
			tk.WriteString("&at=")
			t := tk.String()
			return f.trackInfo.GetTrackURL() + t, f.trackInfo.GetHaproxy() + t, f.trackInfo.GetBidHaproxy() + t, ed
		}
	}
	return "", "", "", ""
}

func (f *filler) bSprintf(format string, a ...interface{}) string {
	var builder strings.Builder
	_, _ = fmt.Fprintf(&builder, format, a...)
	return builder.String()
}

func (f *filler) urlEncode(log *model.LogInfo, ed string) string {
	params := url.Values{}
	plugCB := f.bSprintf("%scid=%s&ccid=%s&zoneid=%s&adid=%s&sid=%s&adsource=%s&ocpxs=%s&ocpxp=%s&dynamictitle=&mixinfo=%s&campaignid=%s&cbed=%s",
		f.trackInfo.GetPlutusCallbackURL(),
		log.CreativeID,
		log.ContentDeliverID,
		log.AdZoneID,
		log.AdID,
		log.SessionID,
		adSourceZhiPlus,
		log.OcpxStatus,
		log.ConversionPrice,
		mixInfo,
		log.CampaignID,
		ed,
	)
	params.Add("plugcb", plugCB)
	return params.Encode()
}

func (f *filler) isFillValidTracks(ctr float64) bool {
	switch {
	case ctr <= validFillMinCtr:
		return rand.Float64() <= validFillMinRate
	case ctr >= validFillMaxCtr:
		return rand.Float64() <= validFillMaxRate
	default:
		return rand.Float64() <= 1.25*ctr+0.25
	}
}

func (f *filler) generateViewTracks(info *itemInfo, extraParam *tracksExtraParam, viewXTrack, ed string) []string {
	tracks := make([]string, 0, len(info.ci.ViewTracks)+1)
	for _, u := range info.ci.ViewTracks {
		if u == "" {
			continue
		}
		if !strings.Contains(u, "__") {
			tracks = append(tracks, u)
			continue
		}
		creativeIDStr := strconv.FormatInt(info.ci.CreativeID, 10)
		t := newTrack(info.bt, extraParam, trackTypeView, ed, info.sessionID, creativeIDStr, info.ci.ContentLandingURL)
		tracks = append(tracks, newMacroReplace(t).replaceThirdTrack(u, info.pi))
	}
	tracks = append(tracks, viewXTrack)
	return tracks
}

func (f *filler) generateViewXTracks(info *itemInfo, extraParam *tracksExtraParam, viewXTrack, validTrack, ed string) []string {
	tracks := make([]string, 0, len(info.ci.ValidTracks))
	tracks = append(tracks, viewXTrack)

	if !f.isFillValidTracks(info.itemCtx.PredictCTR) {
		return tracks
	}
	for _, u := range info.ci.ValidTracks {
		if u == "" {
			continue
		}
		if !strings.Contains(u, "__") {
			tracks = append(tracks, u)
			continue
		}
		creativeIDStr := strconv.FormatInt(info.ci.CreativeID, 10)
		t := newTrack(info.bt, extraParam, trackTypeViewX, ed, info.sessionID, creativeIDStr, info.ci.ContentLandingURL)
		tracks = append(tracks, newMacroReplace(t).replaceThirdTrack(u, info.pi))
	}
	tracks = append(tracks, validTrack)
	return tracks
}

func (f *filler) generateClickTracks(info *itemInfo, extraParam *tracksExtraParam, clickTrack, ed string) []string {
	tracks := make([]string, 0, len(info.ci.ClickTracks)+1)
	for _, u := range info.ci.ClickTracks {
		if u == "" {
			continue
		}
		if !strings.Contains(u, "__") {
			tracks = append(tracks, u)
			continue
		}
		creativeIDStr := strconv.FormatInt(info.ci.CreativeID, 10)
		t := newTrack(info.bt, extraParam, trackTypeClick, ed, info.sessionID, creativeIDStr, info.ci.ContentLandingURL)
		tracks = append(tracks, newMacroReplace(t).replaceThirdTrack(u, info.pi))
	}
	tracks = append(tracks, clickTrack)
	return tracks
}

package filllogic

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/framework/util"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func newDeliverLog(ctx *macro.Context, info *itemInfo, sign string, ark int, search bool, isDev bool) *model.LogInfo {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	contents := strings.Split(info.ci.Content, ":")
	isCost := model.DefaultIsCost
	if isDev {
		isCost = model.NotCost
		ctx.SetString("is_cost", model.NotCost)
	}

	relInfo, _ := json.Marshal(map[string]float64{
		"cos_sim":      info.itemCtx.CosSim,
		"query_recall": info.itemCtx.QueryRecall,
	})

	dl := &model.LogInfo{
		RequestID:             info.modelCtx.Request.GetRequestId(),
		SessionID:             info.sessionID,
		ActionType:            model.ActionTypeDeliver,
		ContentID:             contents[1],
		ContentType:           contents[0],
		LoginUserID:           strconv.FormatInt(info.modelCtx.Request.GetMemberId(), 10),
		Platform:              strconv.FormatInt(model.GetUserOS(info.modelCtx.Request), 10),
		Timestamp:             ts,
		AdZoneID:              strconv.FormatInt(model.ZoneID, 10),
		AdvertiserID:          strconv.FormatInt(info.pi.AdvertiserID, 10),
		AdID:                  strconv.FormatInt(info.pi.AdID, 10),
		CampaignID:            strconv.FormatInt(info.pi.CampID, 10),
		CreativeID:            strconv.FormatInt(info.ci.CreativeID, 10),
		CostType:              strconv.FormatInt(int64(info.pi.CostType), 10),
		IsCost:                isCost,
		Cost:                  strconv.FormatFloat(info.itemCtx.Cost, 'f', -1, 64),
		BidPrice:              strconv.FormatFloat(info.itemCtx.BidPrice, 'f', -1, 64),
		AdBidPrice:            strconv.FormatFloat(info.pi.AdBidPrice, 'f', -1, 64),
		UUID:                  sign,
		CityCode:              info.modelCtx.Request.GetArea(),
		CityLife:              info.modelCtx.Request.GetLiveArea(),
		ContentGroupID:        strconv.FormatInt(info.ci.ContentGroupID, 10),
		Source:                strconv.FormatInt(int64(info.pi.Source), 10),
		TopicList:             strconv.FormatInt(int64(info.item.RecallType()[0]), 10),
		AdRelevance:           strconv.FormatFloat(info.itemCtx.PredictCTR, 'f', -1, 64),
		OcpxCvr:               strconv.FormatFloat(info.itemCtx.PredictCVR, 'f', -1, 64),
		AdRank:                strconv.FormatInt(int64(ark+1), 10),
		DeliverTimeStamp:      ts,
		StartIndex:            strconv.FormatInt(info.modelCtx.Request.GetStartIndex(), 10),
		OcpxStatus:            strconv.FormatInt(int64(info.pi.OcpxType), 10),
		OcpxGoal:              strconv.FormatInt(info.pi.OcpxGoal, 10),
		ConversionPrice:       strconv.FormatFloat(info.pi.OcpxPrice, 'f', 6, 64),
		ClusterID:             info.ci.ClusterID,
		SimHashID:             strconv.FormatInt(info.ci.SimHashID, 10),
		ContentTarget:         info.pi.ContentTarget,
		UserIP:                info.modelCtx.Request.GetUserIp(),
		UserAgent:             info.modelCtx.Request.GetUserAgent(),
		ZaClientID:            info.modelCtx.Request.GetClientId(),
		QuestionID:            strconv.FormatInt(info.modelCtx.Request.GetQuestionId(), 10),
		TrafficSource:         strconv.Itoa(int(odysseus.TrafficSource_INSTATION)),
		PluginHasCallback:     strconv.Itoa(info.ci.PluginHasCallback),
		IsGoods:               strconv.Itoa(info.ci.IsGoods),
		ContentPluginRelation: strings.Join(info.ci.ContentPluginRelation, ","),
		Ecpm:                  strconv.FormatFloat(info.itemCtx.ECPM, 'f', -1, 64),
		UserIndustryID:        strconv.FormatInt(info.pi.UserIndustryID, 10),
		ContentAttachUID:      strconv.FormatInt(info.ci.ContentAttachUID, 10),
		UID:                   strconv.FormatInt(info.ci.UID, 10),
		ProductID:             strconv.FormatInt(info.pi.ProductID, 10),
		CheckBudget:           strconv.Itoa(info.ci.CheckBudget),
		StartTime:             strconv.FormatInt(info.modelCtx.StratTime, 10),
		ExpName:               model.ExpName,
		UserGender:            strconv.FormatInt(info.modelCtx.Request.GetGender(), 10),
		UserAge:               strconv.FormatInt(info.modelCtx.Request.GetAge(), 10),
		IDFA:                  info.modelCtx.DeviceInfo.IDFA,
		IMEI:                  info.modelCtx.DeviceInfo.IMEI,
		OAID:                  info.modelCtx.DeviceInfo.OAID,
		AndroidID:             info.modelCtx.DeviceInfo.AndroidID,
		MAC:                   info.modelCtx.DeviceInfo.MAC,
		DeviceType:            info.modelCtx.DeviceInfo.DeviceType,
		OS:                    info.modelCtx.DeviceInfo.OS,
		Release:               info.modelCtx.DeviceInfo.OsVersion,
		Brand:                 info.modelCtx.DeviceInfo.Brand,
		Model:                 info.modelCtx.DeviceInfo.Model,
		OperatorType:          info.modelCtx.DeviceInfo.Operator,
		NetworkType:           info.modelCtx.DeviceInfo.NetworkType,
		ClientVersion:         info.modelCtx.DeviceInfo.ClientVersion,
		Refer:                 info.modelCtx.DeviceInfo.Refer,
		ZaRequestID:           info.modelCtx.DeviceInfo.ZaRequestID,
		Relinfo:               string(relInfo),
	}
	if ci := strings.Split(info.ci.ID, ":"); len(ci) >= 1 {
		dl.ContentDeliverID = ci[1]
	}
	if odysseus.TrafficSource(info.pi.TrafficSource) == odysseus.TrafficSource_OUTSTATION {
		dl.TrafficSource = strconv.Itoa(int(odysseus.TrafficSource_OUTSTATION))
	}
	if tm := info.modelCtx.Request.GetTransmission(); tm != nil {
		dl.IsCost = strconv.FormatInt(tm.GetIsCost(), 10)
		dl.Channel = tm.GetZocaTransmission().GetChannel()
		dl.ThirdUserID = tm.GetZocaTransmission().GetUid()
		if infos := tm.GetZocaTransmission().GetImpInfo(); len(infos) > 0 {
			dl.ThirdAppName = url.PathEscape(infos[0].GetAppName())
		}
		dl.ThirdZoneID = tm.GetZocaTransmission().GetExtraInfo()["posid"]
	}
	if model.IsLowBudgetChannel(info.modelCtx.Channel.LowBudget) && info.pi.PreciseServingLevel != 0 && info.pi.PreciseServingLevel != 4 {
		dl.PreciseServingLevel = strconv.FormatInt(int64(info.pi.PreciseServingLevel), 10)
	}
	if model.IsSpecialFlow(info.modelCtx.Request) {
		dl.ActionType = model.ActionTypeFtDeliver
	}

	if search && info.ci.Placement == model.OnlySearchCreative && info.pi.SearchBidPrice > 0 {
		dl.VirtualZoneID = model.SearchZoneIDStr
		statsd.Increment(fmt.Sprintf("%s.search.creative.%d.count", metrics.Prefix, info.ci.CreativeID))
	}

	if val := info.itemCtx.SelectedPluginID; val != "" {
		dl.PluginID = val
	}

	info.item.SetString("session_id", info.sessionID)
	info.item.SetString("uuid", sign)
	info.item.SetInt("ad_rank", ark+1)
	info.item.SetString("ts", ts)
	info.item.SetInt64("recall_type", int64(info.item.RecallType()[0]))
	info.item.SetString("content_plugin_relation", strings.Join(info.ci.ContentPluginRelation, ","))
	if cd := strings.Split(info.ci.ID, ":"); len(cd) == 2 {
		info.item.SetString("content_deliver_id", cd[1])
	}

	if model.IsSpecialFlow(info.modelCtx.Request) {
		info.item.SetString("action_type", model.ActionTypeFtDeliver)
	} else {
		info.item.SetString("action_type", model.ActionTypeDeliver)
	}

	return dl
}

type extraInfo struct {
	IsCard                    bool              `json:"is_card"`
	ZocaServingLevel          int8              `json:"zm_serving_level,omitempty"`
	PreciseServingLevel       int8              `json:"zm_precise_serving_level,omitempty"`
	ID                        string            `json:"id"`
	PromotionInfo             string            `json:"promotion_info,omitempty"`
	AssingerInfoV3            string            `json:"assigner_info_v3,omitempty"`
	TopstoryInfo              string            `json:"topstory_info,omitempty"`
	Parameters                string            `json:"parameters,omitempty"`
	Sign                      string            `json:"sign,omitempty"`
	ActivityInfo              string            `json:"activity_info,omitempty"`
	EndPointTrack             string            `json:"-"`
	BillboardMobileExperiment map[string]string `json:"mobile_experiment"`
	NewAsset                  string            `json:"new_asset"`
	VoteupCount               string            `json:"-"`
	ClickTracks               []string          `json:"click_tracks"`
	ViewTracks                []string          `json:"view_tracks"`
	ViewXTracks               []string          `json:"view_x_tracks"`
	DeliverXTracks            []string          `json:"deliver_x_tracks"`
	ImpressionTracks          []string          `json:"impression_tracks"`
	ConversionTracks          []string          `json:"conversion_tracks"`
	CloseTracks               []string          `json:"close_tracks,omitempty"`
	TopstoryTracks            []string          `json:"topstory_tracks,omitempty"`
	VideoTracks               []string          `json:"video_tracks,omitempty"`
	VideoPlayTracks           []string          `json:"video_play_tracks"`
	DebugTracks               []string          `json:"debug_tracks"`
	ViewAsClickTm             int64             `json:"view_as_click_tm"`
	RankFR                    float64           `json:"rank_fr"`
	AdBidPrice                float64           `json:"ad_bid_price"`
	StrategyBidPrice          float64           `json:"strategy_bid_price"`
	RankECPM                  float64           `json:"rank_ecpm"`
	BudgetFactor              float64           `json:"budget_factor"`
}

type tracksExtraParam struct {
	adID            int64
	zoneID          int64
	scheme          string
	campaignID      int64
	advertiserID    int64
	contentID       int64
	contentType     string
	serviceProvider int
}

type track struct {
	*baseTrack
	sessionID    string
	creativeID   string
	landingURL   string
	cb           *callBack
	typ          int
	adID         string
	campaignID   string
	advertiserID string
	contentID    string
	contentType  string
}

func newTrack(bt *baseTrack, extraParam *tracksExtraParam, tye int, ed, sessionID, creativeID, landingURL string) *track {
	return &track{
		baseTrack:    bt,
		sessionID:    sessionID,
		creativeID:   creativeID,
		landingURL:   landingURL,
		cb:           newCallBack(bt, extraParam, sessionID, creativeID, ed),
		typ:          tye,
		adID:         strconv.FormatInt(extraParam.adID, 10),
		campaignID:   strconv.FormatInt(extraParam.campaignID, 10),
		advertiserID: strconv.FormatInt(extraParam.advertiserID, 10),
		contentID:    strconv.FormatInt(extraParam.contentID, 10),
		contentType:  extraParam.contentType,
	}
}

type baseTrack struct {
	idfa        string
	imei        string
	oaid        string
	caid        string
	caid2       string
	androidID   string
	platform    int64
	userIP      string
	userAgent   string
	networkType string
	mac         string
	lng         string
	lat         string
	lngLat      string
	requestID   string
	isDuIDFA    bool
}

func newBaseTrack(ctx *model.Context) *baseTrack {
	return &baseTrack{
		requestID:   ctx.Request.GetRequestId(),
		userIP:      ctx.Request.GetUserIp(),
		idfa:        ctx.DeviceInfo.IDFA,
		imei:        ctx.DeviceInfo.IMEI,
		oaid:        ctx.DeviceInfo.OAID,
		androidID:   ctx.DeviceInfo.AndroidID,
		mac:         ctx.DeviceInfo.MAC,
		lng:         ctx.DeviceInfo.Longitude,
		lat:         ctx.DeviceInfo.Latitude,
		lngLat:      ctx.DeviceInfo.LngLat,
		networkType: ctx.DeviceInfo.NetworkType,
		userAgent:   ctx.Request.GetHeader()[model.HeaderUserAgent],
		platform:    model.GetUserOS(ctx.Request),
	}
}

type callBack struct {
	url    string
	params *callBackReplaceParams
}

func newCallBack(bt *baseTrack, extraParam *tracksExtraParam, si, creativeID, ed string) *callBack {
	return &callBack{
		params: &callBackReplaceParams{
			sessionID:       si,
			platform:        bt.platform,
			zoneID:          extraParam.zoneID,
			adID:            extraParam.adID,
			creativeID:      creativeID,
			scheme:          extraParam.scheme,
			ed:              ed,
			advertiserID:    strconv.FormatInt(extraParam.advertiserID, 10),
			serviceProvider: extraParam.serviceProvider,
		},
	}
}

type callBackReplaceParams struct {
	sessionID       string
	platform        int64
	zoneID          int64
	adID            int64
	creativeID      string
	scheme          string
	ed              string
	advertiserID    string
	serviceProvider int
}

func (cb *callBack) newCallBackURL() {
	aid := func() string {
		if cb.params.adID == 0 {
			return callBackAID
		}
		return strconv.FormatInt(cb.params.adID, 10)
	}()

	cid := func() string {
		if cb.params.creativeID == "" {
			return callBackCID
		}
		return cb.params.creativeID
	}()

	cbed := func() string {
		if cb.params.ed == "" {
			return callBackCBED
		}
		return cb.params.ed
	}()

	cb.url = util.BSprintf("%s?si=%s&zid=%s&aid=%s&cid=%s&event=%s&value=%s&ts=%s&ad_si=%s&cbed=%s&cmixid=%s&service_provider=%d",
		cb.params.scheme,
		cb.params.sessionID,
		strconv.FormatInt(cb.params.zoneID, 10),
		aid,
		cid,
		callBackEvent,
		callBackValue,
		callBackTS,
		cb.params.sessionID,
		cbed,
		callBackMixID,
		cb.params.serviceProvider,
	)
}

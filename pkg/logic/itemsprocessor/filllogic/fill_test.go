package filllogic

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/crypto"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func buildPI() *model.PromotionInfo {
	return &model.PromotionInfo{
		ID:           "pt:1",
		TemplateName: "card_app_feed",
		AdvertiserID: 1,
		CampID:       1,
		AdID:         1,
		ProductID:    1,
		StartTime:    1573285261,
		EndTime:      0,
		PlanPv:       100,
		BidPrice:     109,
		ServingLevel: 0,
		CostType:     0,
		Status:       1,
		OcpxPrice:    1.1,
		Source:       2,
	}
}

func buildCI() *model.CreativeInfo {
	return &model.CreativeInfo{
		ID:                "ct:1",
		PID:               "pt:1",
		CreativeID:        1,
		UID:               1,
		ContentGroupID:    1,
		Content:           "answer:1",
		Imps:              3,
		Pv:                1,
		ClickTracks:       []string{"https://tanx.com?typ=click&imei=__IMEI__&idfa=__IDFA__&sessionid=__SESSIONID__&cb=__CALLBACK__"},
		ValidTracks:       []string{"https://tanx.com?typ=valid&imei=__IMEI__&idfa=__IDFA__&sessionid=__SESSIONID__&cb=__CALLBACK__"},
		ContentLandingURL: "https://www.zhihu.com/question/36070602/answer/669801762",
	}
}

func buildReqParam() *odysseus.GetPromotionContentsRequest {
	param := &odysseus.GetPromotionContentsRequest{
		MemberId:  123,
		UserIp:    "123.4.6.3",
		RequestId: "12345678",
		Area:      "110000",
		LiveArea:  "120000",
		Platform:  odysseus.Platform_ANDROID_PHONE,
		Header: map[string]string{
			"x-app-version":    "6.21.0",
			"x-za-request-id":  "23dkf",
			"baggage-flow-tag": "1",
		},
		Currency: &odysseus.CurrencyParam{
			RequestId: "12345678",
		},
		Transmission: &odysseus.Transmission{
			IsCost: 0,
			ZocaTransmission: &odysseus.ZocaTransmission{
				Uid: "1234567",
				ImpInfo: []*odysseus.ZocaImpInfo{
					{
						AppName: "zhihu",
					},
				},
			},
		},
	}
	return param
}

func buildTrackInfo() *options.TrackOptions {
	return &options.TrackOptions{
		TrackURL:          "https://sugar.zhihu.com/ad-track/zplus_log?",
		Haproxy:           "http://proxy-ad-track-zplus:10000/ad-track/zplus_log?",
		BidHaproxy:        "http://proxy-ad-track-zplus-bid:10000/ad-track/zplus/bid?",
		CallbackURL:       "https://sugar.zhihu.com/ad-track/zplus_callback",
		PlutusCallbackURL: "https://sugar.zhihu.com/plutus_adreaper_callback?",
		Xor: &options.XorInfo{
			PubKey: "pubKey",
			CrcLen: 8,
		},
	}
}

func Test_filler_packageExtra(t *testing.T) {
	sessionID := uuid.New().String()
	k, _ := options.NewProducer("data.ad-track.zplus-log")
	fill, _ := NewFiller(buildTrackInfo(), k, false, false)
	reqParam := buildReqParam()
	item := macro.ItemBuilder().Build()
	item.SetRecallType([]macro.RecallType{macro.RecallType_Tag})
	model.SetItemContext(item, &model.ItemContext{
		PredictCTR: 0.102345678,
		Cost:       2,
		BidPrice:   109,
		CP: &model.CP{
			CI: buildCI(),
			PI: buildPI(),
		},
	})
	itemCtx, _ := model.GetItemContext(item)
	modelCtx := &model.Context{
		Channel: &model.Channel{
			ID:          0,
			BudgetLevel: 0,
			LowBudget:   "",
			BonusFactor: 0,
		},
		DeviceInfo: model.NewDeviceInfo(reqParam),
		Request:    reqParam,
	}
	info := &itemInfo{
		item:      item,
		ci:        buildCI(),
		pi:        buildPI(),
		itemCtx:   itemCtx,
		modelCtx:  modelCtx,
		bt:        newBaseTrack(modelCtx),
		sessionID: sessionID,
		index:     0,
	}

	ctx := macro.ContextBuilder().Build()
	ctx.SetString("third_app_name", "zhihu")
	ctx.SetString("third_user_id", "1234567")
	ctx.SetString("is_cost", strconv.FormatInt(reqParam.Transmission.IsCost, 10))
	model.SetContext(ctx, modelCtx)
	s0 := fill.packageExtra(ctx, &macro.User{}, info, 0)
	u, err := url.Parse(s0.DeliverXTracks[0])
	assert.Nil(t, err)
	q, _ := url.ParseQuery(u.RawQuery)
	assert.Equal(t, model.EncryptDeliverX, q.Get("at"))
	u, err = url.Parse(s0.EndPointTrack)
	assert.Nil(t, err)
	q, _ = url.ParseQuery(u.RawQuery)
	assert.Equal(t, model.EncryptFeedInfo, q.Get("at"))
	assert.Contains(t, s0.EndPointTrack, "rki=__RANK__INFO__")
	assert.Contains(t, s0.EndPointTrack, "fri=__FILTER__INFO__")
	assert.Contains(t, s0.EndPointTrack, "fin=1")
	for _, trackURL := range s0.ClickTracks {
		paths := strings.Split(trackURL, "?")
		elements := strings.Split(paths[1], "&")
		for _, element := range elements {
			if !strings.Contains(element, "cb=") {
				continue
			}
			element = strings.TrimPrefix(element, "cb=")
			element, err := url.QueryUnescape(element)
			assert.Nil(t, err)
			cbPaths := strings.Split(element, "?")
			assert.Equal(t, fill.trackInfo.GetCallbackURL(), cbPaths[0])
			cbElements := strings.Split(cbPaths[1], "&")
			assert.Len(t, cbElements, 11)
		}
	}

	for _, track := range s0.ImpressionTracks {
		paths := strings.Split(track, "?")
		assert.Equal(t, fill.trackInfo.GetTrackURL(), paths[0]+"?")
		elements := strings.Split(paths[1], "&")
		assert.Contains(t, elements, "tan=zhihu")
		assert.Contains(t, elements, "tui=1234567")
		for _, element := range elements {
			if strings.Contains(element, "ed=") {
				xxx, _ := base64.URLEncoding.DecodeString(element[3:])
				res, _ := crypto.XorDecrypt(xxx, []byte(fill.trackInfo.GetPubKey()), fill.trackInfo.GetCrcLen())
				encrypts := strings.Split(string(res), "&")
				assert.Contains(t, encrypts, "so=2")
				assert.Contains(t, encrypts, "ark=1")
				assert.Contains(t, encrypts, "cgi=1")
				assert.Contains(t, encrypts, "pri=1")
				assert.Contains(t, encrypts, "ic=0")
			} else if strings.Contains(element, "at=") {
				assert.Contains(t, model.EncryptImpression, element[3:])
			}
		}
	}

	for _, track := range s0.ViewTracks {
		paths := strings.Split(track, "?")
		assert.Equal(t, fill.trackInfo.GetTrackURL(), paths[0]+"?")
		elements := strings.Split(paths[1], "&")
		for _, element := range elements {
			if strings.Contains(element, "ed=") {
				xxx, _ := base64.URLEncoding.DecodeString(element[3:])
				res, _ := crypto.XorDecrypt(xxx, []byte(fill.trackInfo.GetPubKey()), fill.trackInfo.GetCrcLen())
				encrypts := strings.Split(string(res), "&")
				assert.Contains(t, encrypts, "so=2")
				assert.Contains(t, encrypts, "ark=1")
				assert.Contains(t, encrypts, "cgi=1")
				assert.Contains(t, encrypts, "pri=1")
			} else if strings.Contains(element, "at=") {
				assert.Contains(t, model.EncryptView, element[3:])
			}
		}
	}

	for _, track := range s0.DeliverXTracks {
		paths := strings.Split(track, "?")
		assert.Equal(t, fill.trackInfo.GetHaproxy(), paths[0]+"?")
		elements := strings.Split(paths[1], "&")
		for _, element := range elements {
			if strings.Contains(element, "ed=") {
				xxx, _ := base64.URLEncoding.DecodeString(element[3:])
				res, _ := crypto.XorDecrypt(xxx, []byte(fill.trackInfo.GetPubKey()), fill.trackInfo.GetCrcLen())
				encrypts := strings.Split(string(res), "&")
				assert.Contains(t, encrypts, "so=2")
				assert.Contains(t, encrypts, "ark=1")
				assert.Contains(t, encrypts, "cgi=1")
				assert.Contains(t, encrypts, "pri=1")
			} else if strings.Contains(element, "at=") {
				assert.Contains(t, model.EncryptDeliverX, element[3:])
			}
		}
	}

	assert.Nil(t, s0.CloseTracks)
	assert.Equal(t, s0.PromotionInfo, "")
	assert.Equal(t, s0.ID, "1")
	index := strings.Index(s0.Parameters, "%26cbed%3D")
	if index != -1 {
		assert.Equal(t, s0.Parameters[:index],
			"plugcb=https%3A%2F%2Fsugar.zhihu.com%2Fplutus_adreaper_callback%3Fcid%3D1%26ccid%3D1%26zoneid%3D10005%26adid%3D1%26sid%3D"+sessionID+"%26adsource%3Dzhi_plus%26ocpxs%3D0%26ocpxp%3D1.100000%26dynamictitle%3D%26mixinfo%3D__MIX__INFO__%26campaignid%3D1",
		)
	}
}

func Test_filler_packageTrackEncrypt(t *testing.T) {
	dl := &model.LogInfo{
		ContentType:         "answer",
		ContentID:           "1",
		ContentGroupID:      "234",
		LoginUserID:         "123",
		AdRank:              "10",
		Platform:            "2",
		SessionID:           "511eca1e-e66e-46c5-9a22-c22f71c10d49",
		UserIP:              "123.4.6.3",
		AdZoneID:            "10005",
		AdvertiserID:        "1",
		AdID:                "1",
		UID:                 "1",
		CampaignID:          "1",
		CreativeID:          "1",
		CostType:            "0",
		Cost:                "2",
		BidPrice:            "109",
		CityCode:            "110000",
		CityLife:            "120000",
		ContentDeliverID:    "1",
		RequestID:           "12345678",
		Source:              "2",
		AdRelevance:         "0.0456",
		StartTime:           "123456789",
		ThirdAppName:        "zhihu",
		ThirdUserID:         "1234576",
		ProductID:           "1234567",
		PluginHasCallback:   "1",
		PreciseServingLevel: "2",
		VirtualZoneID:       model.SearchZoneIDStr,
	}
	k, _ := options.NewProducer("data.ad-track.zplus-log")
	fill, _ := NewFiller(buildTrackInfo(), k, false, false)

	oTrack, iTrack, bidTrack, _ := fill.packageTrackEncrypt(dl)
	o := strings.Split(oTrack, "?")
	assert.Equal(t, fill.trackInfo.GetTrackURL(), o[0]+"?")

	i := strings.Split(iTrack, "?")
	assert.Equal(t, fill.trackInfo.GetHaproxy(), i[0]+"?")

	b := strings.Split(bidTrack, "?")
	assert.Equal(t, fill.trackInfo.GetBidHaproxy(), b[0]+"?")

	elements2 := strings.Split(oTrack, "?")
	elements := strings.Split(elements2[1], "&")
	assert.Contains(t, elements, "tan=zhihu")
	assert.NotContains(t, elements, "cty=answer")
	assert.Contains(t, elements, "at=")
	for _, element := range elements {
		if !strings.Contains(element, "ed=") {
			continue
		}
		xxx, _ := base64.URLEncoding.DecodeString(element[3:])
		res, _ := crypto.XorDecrypt(xxx, []byte(fill.trackInfo.GetPubKey()), fill.trackInfo.GetCrcLen())
		encrypts := strings.Split(string(res), "&")
		assert.Contains(t, encrypts, "cty=answer")
		assert.Contains(t, encrypts, "bp=109")
		assert.Contains(t, encrypts, "so=2")
		assert.Contains(t, encrypts, "ark=10")
		assert.Contains(t, encrypts, "cgi=234")
		assert.Contains(t, encrypts, "pri=1")
		assert.Contains(t, encrypts, "rpri=1234567")
		assert.Contains(t, encrypts, "phc=1")
		assert.Contains(t, encrypts, "zpsl=2")
		assert.Contains(t, encrypts, "vzi=10001")
	}
}

func Test_filler_packageContent(t *testing.T) {
	sessionID := uuid.New().String()
	k, _ := options.NewProducer("data.ad-track.zplus-log")
	fill, _ := NewFiller(buildTrackInfo(), k, false, false)
	reqParam := buildReqParam()
	item := macro.ItemBuilder().Build()
	item.SetRecallType([]macro.RecallType{macro.RecallType_Tag})
	model.SetItemContext(item, &model.ItemContext{
		ECPM:       20,
		PredictCTR: 0.1,
		Cost:       205,
		Allowance:  0.2,
		SelectedMaterial: &model.Material{
			GroupID: 1,
			TitleID: 2,
			DescID:  3,
			ImageID: 4,
		},
	})
	itemCtx, _ := model.GetItemContext(item)
	modelCtx := &model.Context{
		Channel: &model.Channel{
			ID:          0,
			BudgetLevel: 0,
			LowBudget:   "",
			BonusFactor: 0,
		},
		DeviceInfo: model.NewDeviceInfo(reqParam),
		Request:    reqParam,
	}
	info := &itemInfo{
		item: item,
		ci: &model.CreativeInfo{
			ID:      "ct:1",
			Content: "answer:1",
		},
		pi: &model.PromotionInfo{
			AdvertiserID: 111,
		},
		itemCtx:   itemCtx,
		modelCtx:  modelCtx,
		bt:        newBaseTrack(modelCtx),
		sessionID: sessionID,
	}

	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{})
	result := fill.packageContent(ctx, &macro.User{}, info, 0)
	assert.Equal(t, result.AdvertiserId, int64(111))
	assert.Equal(t, 0.2, result.Allowance)
	assert.Equal(t, float64(200), result.Price)
	assert.Equal(t, int64(1), result.RespTransmission.RespZocaTransmission.MaterialGroupId)
	assert.Equal(t, int64(2), result.RespTransmission.RespZocaTransmission.TitleId)
	assert.Equal(t, int64(3), result.RespTransmission.RespZocaTransmission.DescId)
	assert.Equal(t, int64(4), result.RespTransmission.RespZocaTransmission.ImageId)
}

func Test_filler_isFillValidTracks(t *testing.T) {

	fill := &filler{}
	succV1 := 0
	for i := 0; i < 1000; i++ {
		if fill.isFillValidTracks(0.03) {
			succV1++
		}
	}
	fmt.Println(float64(succV1) / 1000)

	succV2 := 0
	for i := 0; i < 1000; i++ {
		if fill.isFillValidTracks(0.2) {
			succV2++
		}
	}
	fmt.Println(float64(succV2) / 1000)

	succV3 := 0
	for i := 0; i < 1000; i++ {
		if fill.isFillValidTracks(0.09) {
			succV3++
		}
	}
	fmt.Println(float64(succV3) / 1000)
}

func Test_filler_urlEncode(t *testing.T) {
	dl := &model.LogInfo{
		CreativeID:       "1",
		ContentDeliverID: "1",
		AdZoneID:         "10005",
		AdID:             "1",
		SessionID:        "511eca1e-e66e-46c5-9a22-c22f71c10d49",
		OcpxStatus:       "0",
		ConversionPrice:  "0",
		CampaignID:       "1",
	}
	k, _ := options.NewProducer("data.ad-track.zplus-log")
	fill, _ := NewFiller(buildTrackInfo(), k, false, false)
	result := fill.urlEncode(dl, "ed")
	assert.Equal(t, result, "plugcb=https%3A%2F%2Fsugar.zhihu.com%2Fplutus_adreaper_callback%3Fcid%3D1%26ccid%3D1%26zoneid%3D10005%26adid%3D1%26sid%3D511eca1e-e66e-46c5-9a22-c22f71c10d49%26adsource%3Dzhi_plus%26ocpxs%3D0%26ocpxp%3D0%26dynamictitle%3D%26mixinfo%3D__MIX__INFO__%26campaignid%3D1%26cbed%3Ded")
}

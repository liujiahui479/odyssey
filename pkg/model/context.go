package model

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/context"
)

const contextKey = "model_context"

func SetContext(ctx *macro.Context, c *Context) {
	ctx.Set(contextKey, c)
}

func GetContext(ctx *macro.Context) (*Context, bool) {
	if ctx == nil {
		return nil, false
	}

	c, ok := ctx.Get(contextKey)
	if !ok {
		return nil, false
	}
	return c.(*Context), true
}

type Context struct {
	Request    *odypb.GetPromotionContentsRequest `prop:"deprecated"`
	DeviceInfo *DeviceInfo                        `prop:"deprecated"`
	Channel    *Channel

	MaterialBeta *BetaDisMeta

	AdBlacklist       map[int64]struct{}
	PluginBlacklist   map[string]struct{}
	MediaType         []int64
	PluginDomain      map[string]struct{}
	BidDiscountFactor float64
	ChannelAvgLambda  float64
	DeviceID          string
	AdvertiserTarget  []string

	Feature   *feature.ContextInfo `prop:"deprecated"`
	StratTime int64

	ChannelHashMemberID string
}

func buildDeviceID(extra map[string]string) string {
	return fmt.Sprintf("%s@%s@%s@%s", extra["idfa"], extra["imei"], extra["oaid"], extra["android_id"])
}

func NewContext(req *odypb.GetPromotionContentsRequest) (*Context, error) {
	if req.GetTransmission() == nil || req.GetTransmission().GetZocaTransmission() == nil {
		return nil, fmt.Errorf("parse req transmission or zoca transmission failed")
	}

	channel := req.GetTransmission().GetZocaTransmission().GetChannel()
	channelID, err := strconv.ParseInt(channel, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse channel %s failed: %w", channel, err)
	}
	var advertiserTarget []string
	targetAdvertiserIDs := GetExtraValue(req, "target_advertiser_ids", "")
	if targetAdvertiserIDs != "" {
		advertiserTarget = strings.Split(targetAdvertiserIDs, ",")
	}
	return &Context{
		Request:    req,
		DeviceInfo: NewDeviceInfo(req),
		Channel: &Channel{
			ID:                channelID,
			BudgetLevel:       req.GetTransmission().GetZocaTransmission().GetBudgetLevel(),
			LowBudget:         GetExtraValue(req, "channel_low_budget", "0"),
			PosID:             strings.Split(GetExtraValue(req, "posid", ""), ",")[0],
			BonusFactor:       200,
			BonusCvrPower:     1.25,
			BonusStrategy:     "half",
			BonusUpperBounder: 6,
		},
		MaterialBeta:        &BetaDisMeta{Alpha: 4, Beta: 100}, //nolint:gomnd // 降级方案
		AdBlacklist:         GetAdvertiserBlacklist(req),
		PluginBlacklist:     GetPluginBlacklist(req),
		MediaType:           req.GetTransmission().GetZocaTransmission().GetMediaType(),
		PluginDomain:        GetPluginDomain(req),
		BidDiscountFactor:   req.GetTransmission().GetBidDiscountFactor(),
		DeviceID:            buildDeviceID(req.GetTransmission().GetZocaTransmission().GetExtraInfo()),
		Feature:             buildContextFeature(req),
		StratTime:           time.Now().Unix(),
		ChannelHashMemberID: channel + ":" + req.GetMemberHashId(),
		ChannelAvgLambda:    1.0,
		AdvertiserTarget:    advertiserTarget,
	}, nil
}

func buildContextFeature(req *odypb.GetPromotionContentsRequest) *feature.ContextInfo {
	now := time.Now()
	zocaTransmission := req.GetTransmission().GetZocaTransmission()
	device := zocaTransmission.GetDevice()
	extraInfo := zocaTransmission.GetExtraInfo()
	return &feature.ContextInfo{
		Request: &context.Request{
			RequestTime: now.Unix(),
			RequestHour: int32(now.Hour()),
			RequestWeek: int32(now.Weekday()),
		},
		Zleague: &context.ZleagueContext{
			RequestId:    GetDeliverRequestID(req),
			ChannelId:    zocaTransmission.GetChannel(),
			UserIndustry: req.GetUserIndustryIds(),
			Device: &context.Device{
				Type:           int32(device.GetType()),
				Os:             int32(device.GetOs()),
				Network:        int32(device.GetNetwork()),
				Brand:          device.GetBrand(),
				Model:          device.GetModel(),
				Operator:       int32(device.GetOperator()),
				Ip:             device.GetIp(),
				AndroidId:      extraInfo["android_id"],
				Idfa:           extraInfo["idfa"],
				IdfaMd5:        extraInfo["idfa_md5"],
				Imei:           extraInfo["imei"],
				ImeiMd5:        extraInfo["imei_md5"],
				Oaid:           extraInfo["oaid"],
				AppPackageName: extraInfo["app_package_name"],
				Mac:            extraInfo["mac"],
				OsVersion:      extraInfo["os_version"],
			},
			PosId:     strings.Split(extraInfo["posid"], ","),
			Latitude:  extraInfo["latitude"],
			Longitude: extraInfo["longitude"],
		},
	}
}

func (c *Context) DiscountBoost() float64 {
	boostValue := GetExtraValue(c.Request, "discount_boost", "0.0")
	r, err := strconv.ParseFloat(boostValue, 64)
	if err != nil || r == 0.0 {
		return 1.0
	}

	return r
}

func (c *Context) DiscountType() int {
	discountType := GetExtraValue(c.Request, "discount_type", "1")
	r, err := strconv.Atoi(discountType)
	if err != nil {
		return 1
	}
	return r
}

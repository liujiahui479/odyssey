package model

import (
	"math"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	centerThrift "git.in.zhihu.com/thrift-go/commercial_content_center_thrift"
)

type ItemContext struct {
	ZocaServingLevel    int8 `prop:"serving_level" dt:"number" alias:"预算等级"`
	PreciseServingLevel int8 `prop:"precise_serving_level" dt:"number" alias:"低预算订单预算等级"`
	RandomBudget        int  `prop:"random_budget" dt:"number" alias:"预算随机值"`
	BidDiscountFactor   float64
	BidBoostFactor      float64
	Allowance           float64
	BidPrice            float64
	ECPM                float64
	Cost                float64 `prop:"cost" dt:"number" alias:"计费"`
	FinalScore          float64

	OcpcBidPrice             float64
	CpcToOcpcConversionPrice int64

	CreativeMeta     *CreativeMeta
	SelectedMaterial *Material

	SelectedPluginID string

	CP *CP

	PredictCTR float64 `prop:"predict_ctr" dt:"number" alias:"预估CTR"`

	PredictCVR float64 `prop:"predict_cvr" dt:"number" alias:"预估CVR"`
	PredictFR  float64

	AvgFinishRatio float64
	Lambda         float64
	EcpmBoost      float64
	BF             float64
	JfbGtMaxJfb    bool

	OpenPlugin bool `prop:"open_plugin" dt:"number" alias:"插件外投功能开关"`

	CosSim      float64
	QueryRecall float64

	CreativeDeep     float64 `prop:"creative_deep" dt:"number" alias:"预估点击后转率站内均值"`
	CreativeDeepUser float64 `prop:"creative_deep_user" dt:"number" alias:"预估点击后转率站内指定用户均值"`

	PcvrStat *ScoreStats

	Feature *feature.ContentInfo `prop:"deprecated"`

	ChannelContentStat  ContentStat
	InternalContentStat ContentStat

	RecruitTracks    *centerThrift.TrackURLs    `prop:"deprecated"`
	PromotionContent *odysseus.PromotionContent `prop:"deprecated"`

	EPluginCTR float64
	ContentKey string

	Tags map[string][]int64

	BidFactorZoca ZoneBidFactor
	ZoneIDs       []string `prop:"zone_ids" dt:"list" alias:"广告位列表"`
}

func (c *ItemContext) ShouldCpcToOcpc() bool {

	return c.CP.PI.TrafficSource == TrafficSourceInside &&
		(c.CreativeMeta.BidType == 0 || c.CreativeMeta.OcpcStatus == 0 || c.CreativeMeta.OcpxGoal != 15) &&
		!c.CreativeMeta.ShouldOcpc
}

type ECPMThreshold struct {
	Tail20 float64 `redis:"20"`
	Tail30 float64 `redis:"30"`
	Tail40 float64 `redis:"40"`
	Tail50 float64 `redis:"50"`
}

type ScoreStats struct {
	Count     float64 `redis:"count"`
	Sum       float64 `redis:"sum"`
	SquareSum float64 `redis:"squareSum"`
}

func (s *ScoreStats) Mean() float64 {
	if s.Count == 0 {
		return 0
	}
	return s.Sum / s.Count
}

func (s *ScoreStats) Stddev() float64 {
	if s.Count <= 1 {
		return 0.0
	}
	variance := (s.SquareSum - math.Pow(s.Sum, 2)/s.Count) / (s.Count - 1)
	return math.Sqrt(variance)
}

const itemContextKey = "model_item"

func SetItemContext(item *macro.Item, cd *ItemContext) {
	item.Set(itemContextKey, cd)
}

func GetItemContext(item *macro.Item) (*ItemContext, bool) {
	cd, ok := item.Get(itemContextKey)
	if !ok {
		return nil, false
	}
	return cd.(*ItemContext), true
}

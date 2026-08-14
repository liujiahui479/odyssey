package model

import (
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
)

const (
	WeekDayCoefficient = 100
	HourNumPerDay      = 24
)

const (
	CostTypeCPC  int8 = 0
	CostTypeCPM  int8 = 1
	CostTypeOCPC int8 = 2
	CostTypeCPA  int8 = 3
	CostTypeOCPX int8 = 5
)

type ZoneBidFactor struct {
	ZoneID int64 `json:"zoneId"`
	Factor int64 `json:"factor" prop:"zone_bid_factor" dt:"number" alias:"广告位折扣"`
	Valid  int64 `json:"valid" prop:"zone_bid_valid" dt:"number" alias:"广告位状态"`
}

type TargetInfo struct {
	Area     string `json:"area"`
	LiveArea string `json:"live_area"`
}

type AreaTarget struct {
	Area     map[string]struct{}
	LiveArea map[string]struct{}
}

type Targeting struct {
	Area             map[string][]int64 `json:"area"`
	LiveArea         map[string][]int64 `json:"locationArea"`
	AllArea          map[string][]int64 `json:"allArea"`
	Gender           []int64            `json:"gender"`
	Age              []int64            `json:"age"`
	OS               []int64            `json:"os"`
	Interest         []int64            `json:"interest"`
	Time             map[int64][]int64  `json:"time"`
	OrientationCrowd []string           `json:"orientationCrowd"`
	ExcludeCrowd     []string           `json:"excludeCrowd"`

	GenderMap           map[int64]struct{}
	AgeMap              map[int64]struct{}
	OSMap               map[int64]struct{}
	InterestMap         map[string]struct{}
	TimeMap             map[int64]struct{}
	OrientationCrowdMap map[string]struct{}
	ExcludeCrowdMap     map[string]struct{}
}

type PromotionInfo struct {
	CostType                   int8                    `json:"cost_type" prop:"cost_type" dt:"number" alias:"订单类型"`
	ServingLevel               int8                    `json:"serving_level" prop:"zplus_serving_level" dt:"number" alias:"知+预算等级"`
	ZocaServingLevel           int8                    `json:"zoca_serving_level" prop:"zoca_serving_level" dt:"number" alias:"知盟预算等级"`
	PreciseServingLevel        int8                    `json:"-"`
	Status                     int8                    `json:"status"`
	Source                     int8                    `json:"source"`
	TrafficSource              int8                    `json:"traffic_source" prop:"traffic_source" dt:"number" alias:"明投暗投订单"`
	OcpxType                   int8                    `json:"ocpx_status" prop:"ocpx_status" dt:"number" alias:"ocpc阶段"`
	ID                         string                  `json:"pt"`
	PositionIDs                string                  `json:"position_ids"`
	TemplateName               string                  `json:"template_name"`
	AdvertiserID               int64                   `json:"advertiser_id"`
	AgentID                    int64                   `json:"agent_id" prop:"agent_id" dt:"number" alias:"代理商ID"`
	CampID                     int64                   `json:"campaign_id"`
	AdID                       int64                   `json:"ad_id"`
	ProductID                  int64                   `json:"product_id"`
	StartTime                  int64                   `json:"start_time"`
	EndTime                    int64                   `json:"end_time"`
	PlanPv                     int64                   `json:"plan_pv"`
	BidPrice                   float64                 `json:"bid_price" prop:"bid_price" dt:"number" alias:"订单出价"`
	SearchBidPrice             float64                 `json:"search_bid_price"`
	AdBidPrice                 float64                 `json:"-"`
	AdSearchBidPrice           float64                 `json:"-"`
	ServingLevels              map[string]int          `json:"serving_levels"`
	ZocaServingLevels          map[string]int          `json:"zoca_serving_levels"`
	BidFactors                 map[int64]ZoneBidFactor `json:"zone_bid_factor"`
	ContentTarget              string                  `json:"content_target"`
	ZoneIDMap                  map[int64]struct{}      `json:"zone_ids"`
	IndustryID                 int64                   `json:"industry_id"`
	UserIndustryID             int64                   `json:"user_industry_id"`
	Budget                     float64                 `json:"budget"`
	OcpxPrice                  float64                 `json:"conversion_price"`
	OcpxGoal                   int64                   `json:"ocpx_goal"`
	MediaTypeMap               map[int64]struct{}      `json:"media_type"`
	AreaTarget                 AreaTarget              `json:"targeting"`
	Targeting                  Targeting               `json:"target"`
	BootState                  int64                   `json:"boot_info_state"`
	BootID                     int64                   `json:"boot_id"`
	EcpcStatus                 int8                    `json:"ecpc_status"`
	SearchUniversalAdvertising int8                    `json:"search_universal_advertising"`
	ProductName                string                  `json:"product_name"`
	ServiceProvider            int                     `json:"service_provider"`
}

func (p *PromotionInfo) IsOcpcSecond() bool {
	return p.CostType == CostTypeOCPX && odypb.OcpxType(p.OcpxType) == odypb.OcpxType_OCPC
}

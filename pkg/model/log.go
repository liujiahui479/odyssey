package model

import (
	"fmt"
	"strconv"

	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
)

type LogInfo struct {
	RequestID             string `json:"request_id" utag:"ri"`
	SessionID             string `json:"session_id" utag:"si,encrypt"`
	ActionType            string `json:"action_type"`
	ContentID             string `json:"content_id" utag:"ci,encrypt"`
	ContentType           string `json:"content_type" utag:"cty,encrypt"`
	LoginUserID           string `json:"login_user_id" utag:"lui,encrypt"`
	Platform              string `json:"platform" utag:"pt"`
	Timestamp             string `json:"time_stamp"`
	Refer                 string `json:"refer"`
	AdZoneID              string `json:"ad_zone_id" utag:"azi,encrypt"`
	AdvertiserID          string `json:"advertiser_id" utag:"avi,encrypt"`
	AdID                  string `json:"ad_id" utag:"ai,encrypt"`
	UID                   string `json:"product_id" utag:"pri,encrypt"`
	CampaignID            string `json:"campaign_id" utag:"cai,encrypt"`
	CreativeID            string `json:"creative_id" utag:"cri,encrypt"`
	CostType              string `json:"cost_type" utag:"cot,encrypt"`
	Cost                  string `json:"cost" utag:"cos,encrypt"`
	BidPrice              string `json:"bid_price" utag:"bp,encrypt"`
	AdBidPrice            string `json:"ad_bid_price" utag:"abp,encrypt"`
	UUID                  string `json:"uuid"`
	CityCode              string `json:"city_code" utag:"cc"`
	CityLife              string `json:"city_life"  utag:"cl"`
	ContentDeliverID      string `json:"content_deliver_id" utag:"ct,encrypt"`
	ContentGroupID        string `json:"content_group_id" utag:"cgi,encrypt"`
	Source                string `json:"source_type" utag:"so,encrypt"`
	TopicList             string `json:"topic_list"`
	ClientVersion         string `json:"client_version" utag:"cv"`
	AdRelevance           string `json:"ad_relevance"  utag:"ar"`
	OcpxCvr               string `json:"ocpx_cvr" utag:"ocvr,encrypt"`
	AdRank                string `json:"ad_rank" utag:"ark,encrypt"`
	DeliverTimeStamp      string `json:"deliver_time_stamp"`
	ExpName               string `json:"exp_name" utag:"exp"`
	ZaRequestID           string `json:"za_request_id" utag:"zri"`
	OcpxStatus            string `json:"ocpx_status" utag:"ocpxs,encrypt"`
	OcpxGoal              string `json:"ocpx_goal" utag:"ocpxgoal,encrypt"`
	ConversionPrice       string `json:"conversion_price" utag:"ocpxp,encrypt"`
	Channel               string `json:"channel"`
	Currency              string `json:"currency"`
	UserAge               string `json:"age"`
	UserGender            string `json:"gender"`
	UserIP                string `json:"user_ip" utag:"ui"`
	UserAgent             string `json:"ua"`
	ZaClientID            string `json:"za_client_id"`
	QuestionID            string `json:"question_id"`
	AnswerID              string `json:"answer_id"`
	SearchWord            string `json:"search_word"`
	StartIndex            string `json:"start_index"`
	IDFA                  string `json:"idfa"`
	IMEI                  string `json:"imei"`
	OAID                  string `json:"oaid"`
	AndroidID             string `json:"android_id"`
	MAC                   string `json:"mac"`
	IDFV                  string `json:"idfv"`
	DeviceType            string `json:"device_type"`
	OS                    string `json:"os"`
	Release               string `json:"os_release"`
	Brand                 string `json:"manufacturer"`
	Model                 string `json:"device_model"`
	OperatorType          string `json:"operator_type"`
	NetworkType           string `json:"network_type"`
	IsCost                string `json:"is_cost" utag:"ic,encrypt"`
	TrafficSource         string `json:"traffic_source" utag:"tso,encrypt"`
	PluginHasCallback     string `json:"plugin_has_callback" utag:"phc,encrypt"`
	IsGoods               string `json:"is_goods" utag:"igs,encrypt"`
	ContentPluginRelation string `json:"content_plugin_relation" utag:"cpr,encrypt"`
	Ecpm                  string `json:"ecpm"`
	ContainerType         string `json:"container_type"`
	ThirdZoneID           string `json:"third_zone_id"`
	PluginID              string `json:"plugin_id"`
	Relinfo               string `json:"rel_info"`

	UserIndustryID      string `json:"-" utag:"uin,encrypt"`
	ContentAttachUID    string `json:"-" utag:"pri2,encrypt"`
	ProductID           string `json:"-" utag:"rpri,encrypt"`
	PreciseServingLevel string `json:"-" utag:"zpsl,encrypt"`
	CheckBudget         string `json:"-" utag:"chb,encrypt"`
	ThirdUserID         string `json:"-" utag:"tui"`
	ThirdAppName        string `json:"-" utag:"tan"`
	StartTime           string `json:"-" utag:"dts"`
	ClusterID           string `json:"-" utag:"cls,encrypt"`
	SimHashID           string `json:"-" utag:"sim,encrypt"`
	ContentTarget       string `json:"-" utag:"ctt,encrypt"`
	VirtualZoneID       string `json:"-" utag:"vzi,encrypt"`
}

type DeviceInfo struct {
	IDFA          string
	IDFAMd5       string
	IMEI          string
	IMEIMd5       string
	OAID          string
	AndroidID     string
	MAC           string
	Brand         string
	Model         string
	OS            string
	OsVersion     string
	DeviceType    string
	NetworkType   string
	Operator      string
	IP            string
	Latitude      string
	Longitude     string
	LngLat        string
	ClientVersion string
	Refer         string
	ZaRequestID   string
}

func NewDeviceInfo(req *odysseus.GetPromotionContentsRequest) *DeviceInfo {
	zt := req.GetTransmission().GetZocaTransmission().GetDevice()
	var (
		lat = GetExtraValue(req, "latitude", "")
		lng = GetExtraValue(req, "longitude", "")
	)
	di := &DeviceInfo{
		IDFA:        GetExtraValue(req, "idfa", ""),
		IDFAMd5:     GetExtraValue(req, "idfa_md5", ""),
		IMEI:        GetExtraValue(req, "imei", ""),
		IMEIMd5:     GetExtraValue(req, "imei_md5", ""),
		OAID:        GetExtraValue(req, "oaid", ""),
		AndroidID:   GetExtraValue(req, "android_id", ""),
		MAC:         GetExtraValue(req, "mac", ""),
		OsVersion:   GetExtraValue(req, "os_version", ""),
		Brand:       zt.GetBrand(),
		Model:       zt.GetModel(),
		OS:          strconv.FormatInt(zt.GetOs(), 10),
		DeviceType:  strconv.FormatInt(zt.GetType(), 10),
		NetworkType: strconv.FormatInt(zt.GetNetwork(), 10),
		Operator:    strconv.FormatInt(zt.GetOperator(), 10),
	}
	if xAppVersion, ok := req.GetHeader()[HeaderXAppVersion]; ok {
		di.ClientVersion = xAppVersion
	}
	if xRefer, ok := req.GetHeader()[HeaderReferer]; ok {
		di.Refer = xRefer
	}
	if zri, ok := req.GetHeader()[HeaderXZaRequestID]; ok {
		di.ZaRequestID = zri
	}
	if lat != "" && lat != "0" {
		di.Latitude = lat
	}
	if lng != "" && lng != "0" {
		di.Longitude = lng
	}
	if di.Latitude != "" && di.Longitude != "" {
		di.LngLat = fmt.Sprintf("%s,%s", di.Longitude, di.Latitude)
	}
	return di
}

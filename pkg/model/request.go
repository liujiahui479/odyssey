package model

import (
	"strings"

	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
)

const (
	PlatformUnset   int64 = 0
	PlatformIOS     int64 = 1
	PlatformAndroid int64 = 2
	PlatformMacOS   int64 = 3
	PlatformWindows int64 = 4
	PlatformWPhone  int64 = 5
)

const (
	DefaultIsCost            = "1"
	DefaultContainerTypeLong = "1"
	NotCost                  = "0"
)

const (
	ActionTypeRequest   = "request"
	ActionTypeFtRequest = "ft_request"

	ActionTypeDeliver   = "deliver"
	ActionTypeFtDeliver = "ft_deliver"

	ExpName = "zl_odyssey"
)
const DefaultPredictCTR = 0.0

const ZocaCnt int = 50

const (
	ZoneID       = 10005
	SearchZoneID = 10001

	OnlySearchCreative = 2
	SearchZoneIDStr    = "10001"
)

const (
	TrafficSourceNone    = 0
	TrafficSourceInside  = 1
	TrafficSourceOutside = 2
)

const (
	PlacementAll    = 1
	PlacementSearch = 2
)

const (
	EncryptClick      string = "CjEEKVQqOSuIYIdBvEo7Wg=="
	EncryptImpression string = "CjEEI1UzKCU9VjsIXwyIzIulhGWC"
	EncryptView       string = "CjEEPFEmLWm8-o_znDYB"
	EncryptViewX      string = "CjEEPFEmLR820zpS4V8L1jE="
	EncryptValidTouch string = "CjEEPFkvMyQRUT0SUjjPgwqNSpceEg=="
	EncryptConversion string = "CjEEKVctLCU8VjsIX1u2KBLeP1SB"
	EncryptDeliverX   string = "CjEELl0vMzYrVw0fll1t8qj4XUE="
	EncryptFeedInfo   string = "CjEELF0mPh8nSzQIRYVahjjLuoY="
	EncryptVideoPlay  string = "CjEEPFEnPy8RVT4GSP2lJbJWhW_G"
)

const (
	XgFqAll int8 = iota
	XgFqMost
	XgFqHalf
	XgFqLimit
	XgFqQuit
)

const (
	XgZocaFqQuit = 76
)

const (
	HeaderUserAgent      = "user-agent"
	HeaderXZaRequestID   = "x-za-request-id"
	HeaderXAppVersion    = "x-app-version"
	HeaderReferer        = "referer"
	HeaderTrafficSource  = "x-traffic-source"
	HeaderBaggageFlowTag = "baggage-flow-tag"
	HeaderXTrafficApp    = "x-traffic-app"
	HeaderXAdPreview     = "x-ad-preview"
)

func NeedPushMaterial(req *odypb.GetPromotionContentsRequest) bool {
	extra := req.GetTransmission().GetZocaTransmission().GetExtraInfo()
	if len(extra) == 0 {
		return false
	}
	return extra["need_push_material"] == "1"
}

func GetDeliverRequestID(req *odypb.GetPromotionContentsRequest) string {
	return req.GetTransmission().GetZocaTransmission().GetExtraInfo()["deliver_request_id"]
}

func GetAdvertiserBlacklist(req *odypb.GetPromotionContentsRequest) map[int64]struct{} {
	fa := req.GetForbiddenAdvertiserIds()
	if len(fa) == 0 {
		return map[int64]struct{}{}
	}

	res := make(map[int64]struct{}, len(fa))
	for _, f := range fa {
		res[f] = struct{}{}
	}
	return res
}

func GetExtraValue(req *odypb.GetPromotionContentsRequest, key, defaultVal string) string {
	if req.GetTransmission() == nil {
		return defaultVal
	}
	if req.GetTransmission().GetZocaTransmission() == nil {
		return defaultVal
	}
	if req.GetTransmission().GetZocaTransmission().GetExtraInfo() == nil {
		return defaultVal
	}
	val, ok := req.GetTransmission().GetZocaTransmission().GetExtraInfo()[key]
	if ok {
		return val
	}
	return defaultVal
}

func GetPluginDomain(req *odypb.GetPromotionContentsRequest) map[string]struct{} {
	extraInfo := req.GetTransmission().GetZocaTransmission().GetExtraInfo()
	limit, ok := extraInfo["plugin_domain_limit"]
	if !ok || limit == "" {
		return nil
	}
	pl := strings.Split(limit, ",")
	if len(pl) == 0 {
		return nil
	}
	res := make(map[string]struct{}, len(pl))
	for _, p := range pl {
		res[p] = struct{}{}
	}
	return res
}

func GetPluginBlacklist(req *odypb.GetPromotionContentsRequest) map[string]struct{} {
	fpr := req.GetForbiddenPluginRelationIds()
	if len(fpr) == 0 {
		return map[string]struct{}{}
	}

	res := make(map[string]struct{}, len(fpr))
	for _, f := range fpr {
		res[f] = struct{}{}
	}
	return res
}

func GetUserOS(req *odypb.GetPromotionContentsRequest) int64 {
	ua, ok := req.Header[HeaderUserAgent]
	if !ok {
		ua = req.UserAgent
	}

	if ua == "" {
		return PlatformUnset
	}

	if strings.Contains(ua, "iPhone") {
		return PlatformIOS
	}

	if strings.Contains(ua, "Android") {
		return PlatformAndroid
	}

	if strings.Contains(ua, "Windows NT") {
		return PlatformWindows
	}

	if strings.Contains(ua, "Macintosh") {
		return PlatformMacOS
	}

	return PlatformUnset
}

func IsInsideBudget(bl int64) bool {
	return bl == 9999
}

func IsLowBudgetChannel(clb string) bool {
	return clb == "1" || clb == "2"
}

func IsSpecialFlow(req *odypb.GetPromotionContentsRequest) bool {
	return req.Header[HeaderBaggageFlowTag] == "1"
}

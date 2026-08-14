package itemsfilter

import (
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/spf13/cast"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func MinBidFilter(_ *macro.Context, _ *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {

	if pi.TrafficSource == model.TrafficSourceOutside || pi.IsOcpcSecond() {
		return true
	}

	return pi.BidPrice >= MinBidPriceV2
}

func SearchValidFilter(_ *macro.Context, _ *macro.User, ci *model.CreativeInfo, pi *model.PromotionInfo) bool {

	if ci.ContentType != model.AnswerType && ci.ContentType != model.PostType {
		return false
	}

	if ci.Placement == model.PlacementSearch {
		return false
	}

	if pi.CostType != model.CostTypeCPC && pi.CostType != model.CostTypeOCPC && pi.CostType != model.CostTypeOCPX {
		return false
	}

	if _, ok := pi.ZoneIDMap[model.SearchZoneID]; !ok {
		return false
	}

	bid, ok := pi.BidFactors[model.SearchZoneID]
	if ok && bid.Valid == 0 {
		return false
	}

	now := time.Now().Unix()
	if pi.StartTime > now || (pi.EndTime != 0 && pi.EndTime <= now) {
		return false
	}

	return true
}

func SearchWordFilter(_ *macro.Context, _ *macro.User, ci *model.CreativeInfo, pi *model.PromotionInfo) bool {

	return ci.SearchWordRecall == 0
}

func ValidFilter(_ *macro.Context, _ *macro.User, ci *model.CreativeInfo, pi *model.PromotionInfo) bool {

	if pi.TrafficSource == model.TrafficSourceOutside {
		return false
	}

	if ci.Placement == model.PlacementSearch {
		return false
	}

	if ci.ZmStatus != ApprovedStatus {
		return false
	}

	if ci.ContentType != model.AnswerType && ci.ContentType != model.PostType {
		return false
	}

	if _, ok := pi.ZoneIDMap[model.ZoneID]; !ok {
		return false
	}

	bid, ok := pi.BidFactors[model.ZoneID]
	if ok && bid.Valid == 0 {
		return false
	}

	return true
}

func OSFilter(_ *macro.Context, user *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if len(pi.Targeting.OSMap) == 0 {
		return true
	}

	if _, ok := pi.Targeting.OSMap[user.OS()]; ok {
		return true
	}

	return false
}

func LocationFilter(_ *macro.Context, user *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if len(pi.AreaTarget.Area) == 0 && len(pi.AreaTarget.LiveArea) == 0 {
		return true
	}

	area := user.Area()
	if len(pi.AreaTarget.Area) > 0 && area != "" && LocationContain(pi.AreaTarget.Area, area) {
		return true
	}

	liveArea := user.LiveArea()
	return len(pi.AreaTarget.LiveArea) > 0 && liveArea != "" && LocationContain(pi.AreaTarget.LiveArea, liveArea)
}

func GenderFilter(_ *macro.Context, user *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if len(pi.Targeting.GenderMap) == 0 {
		return true
	}

	if _, ok := pi.Targeting.GenderMap[user.Gender()]; ok {
		return true
	}

	return false
}

func AgeFilter(_ *macro.Context, user *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if len(pi.Targeting.AgeMap) == 0 {
		return true
	}

	if _, ok := pi.Targeting.AgeMap[user.Age()]; ok {
		return true
	}

	return false
}

func TimeFilter(_ *macro.Context, _ *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {

	now := time.Now().Unix()
	if pi.StartTime > now || (pi.EndTime != 0 && pi.EndTime <= now) {
		return false
	}

	if len(pi.Targeting.TimeMap) == 0 {
		return true
	}

	timeKey := GetWeekDay()*model.WeekDayCoefficient + int64(time.Now().Hour())
	if _, ok := pi.Targeting.TimeMap[timeKey]; ok {
		return true
	}

	return false
}

func OrientationCrowdFilter(_ *macro.Context, user *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if len(pi.Targeting.OrientationCrowd) == 0 {
		return true
	}

	crowds := user.Crowds()
	for _, t := range pi.Targeting.OrientationCrowd {
		if _, ok := crowds[t]; ok {
			return true
		}
	}
	return false
}

func ExcludeCrowdFilter(_ *macro.Context, user *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	crowds := user.Crowds()
	for _, t := range pi.Targeting.ExcludeCrowd {
		if _, ok := crowds[t]; ok {
			return false
		}
	}
	return true
}

func AdvertiserTargetFilter(ctx *macro.Context, _ *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	zlCtx, _ := model.GetContext(ctx)
	if len(zlCtx.AdvertiserTarget) == 0 {
		return true
	}
	for _, v := range zlCtx.AdvertiserTarget {
		if v == cast.ToString(pi.AdvertiserID) {
			return true
		}
	}
	return false
}

func AdvertiserFilter(ctx *macro.Context, _ *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	zlCtx, _ := model.GetContext(ctx)
	if _, ok := zlCtx.AdBlacklist[pi.AdvertiserID]; ok {
		return false
	}

	return true
}

func PluginRelationFilter(ctx *macro.Context, _ *macro.User, ci *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if pi.AdvertiserID == InspectionFreeAd {
		return true
	}

	zlCtx, _ := model.GetContext(ctx)
	for _, pid := range ci.ContentPluginRelation {
		if _, ok := zlCtx.PluginBlacklist[pid]; ok {
			return false
		}
	}

	return true
}

func MediaTypeFilter(ctx *macro.Context, _ *macro.User, _ *model.CreativeInfo, pi *model.PromotionInfo) bool {
	if pi.TrafficSource == model.TrafficSourceInside {
		return true
	}

	zlCtx, _ := model.GetContext(ctx)
	for _, m := range zlCtx.MediaType {
		if _, ok := pi.MediaTypeMap[m]; ok {
			return true
		}
	}
	return false
}

func PluginDomainFilter(ctx *macro.Context, _ *macro.User, ci *model.CreativeInfo, _ *model.PromotionInfo) bool {
	zlCtx, _ := model.GetContext(ctx)
	if len(zlCtx.PluginDomain) == 0 {
		return true
	}

	pds := strings.Split(ci.ContentPluginDomainRelation, ",")
	for _, pd := range pds {
		if _, ok := zlCtx.PluginDomain[pd]; ok {
			return true
		}
	}
	return false
}

func FrequencyFilter(ctx *macro.Context, _ *macro.User, ci *model.CreativeInfo, pi *model.PromotionInfo) bool {

	return true
}

func RecruitTracksFilter(ctx *macro.Context, _ *macro.User, ci *model.CreativeInfo, pi *model.PromotionInfo) bool {
	return true
}

func GetWeekDay() int64 {
	//nolint:gomnd // 1-7
	switch time.Now().Weekday() {
	case time.Monday:
		return 1
	case time.Tuesday:
		return 2
	case time.Wednesday:
		return 3
	case time.Thursday:
		return 4
	case time.Friday:
		return 5
	case time.Saturday:
		return 6
	case time.Sunday:
		return 7
	}
	return 0
}

func LocationContain(location map[string]struct{}, city string) bool {
	if _, ok := location[city]; ok {
		return true
	}

	province := city[:2] + "0000"
	if _, ok := location[province]; ok {
		return true
	}

	return false
}

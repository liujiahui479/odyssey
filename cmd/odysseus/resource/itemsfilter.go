package resource

import (
	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/advertiserchannellimitdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfilter"
)

func (r *Resource) GetItemsFilter(name string) (common.ItemsFilter, error) {
	itemsFilter, ok := r.ItemsFilter[name]
	if ok {
		return itemsFilter, nil
	}
	opt, ok := lo.Find(r.options.ItemsFilter, func(opt options.Resource[options.ItemsFilter]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	itemsFilter, err = r.NewItemsFilter(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}

	itemsFilter = itemsfilter.NewTelemetryFilter(itemsFilter, name)

	r.ItemsFilter[name] = itemsFilter
	return itemsFilter, nil
}

func (r *Resource) NewItemsFilter(res options.Resource[options.ItemsFilter]) (common.ItemsFilter, error) {
	opt := res.Options
	switch res.Driver {
	case "random":
		return itemsfilter.NewRand(opt.DropRate), nil
	case "budget":
		rate := opt.DeliverRate
		return itemsfilter.NewBudget(rate.Inside, rate.Outside, rate.LbOutside), nil
	case "search_budget":
		rate := opt.DeliverRate
		return itemsfilter.NewSearchBudget(rate.Inside), nil
	case "uniq":
		return itemsfilter.NewUniq()
	case "budget_lack":
		return itemsfilter.NewBudgetLack()
	case "ecpm_low":
		kv, err := r.GetECPMKV(opt.ECPMKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfilter.NewECPMLow(kv)
	case "pctcvr_low":
		kv, err := r.GetPCtCvrKV(opt.PCtCvrKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfilter.NewPCtCVRLow(kv)
	case "plugin_click":
		return itemsfilter.NewPluginClick(opt.PluginClickRate), nil
	case "agent":
		return itemsfilter.NewAgent()
	case "platform":
		straegySDK, err := r.GetStrategy(opt.Strategy)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfilter.NewPlatform(straegySDK, opt.Action)
	case "ctr_threshold":
		return itemsfilter.NewCtrThreshold(opt.PosThreshold), nil
	case "content_audit":
		kv, err := r.GetUnauditItemsKV(opt.UnauditItemsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfilter.NewContentAuditFilter(kv), nil
	case "same_question":
		return itemsfilter.NewSameQuestionFilter(), nil
	case "query_sim":
		return itemsfilter.NewQuerySimFilter(opt.CosSimThreshold, opt.RecallThreshold, opt.Union), nil
	case "material_audit":
		return itemsfilter.NewMaterialAuditFilter(), nil
	case "bid_boost":
		return itemsfilter.NewBidBoostFilter(), nil
	case "click_content":
		return itemsfilter.NewUserClickContentFilter(), nil
	case "plugin_channel":
		return itemsfilter.NewPluginChannelFilter(), nil
	case "user_plugin":
		return itemsfilter.NewUserPluginFilter(), nil
	case "creative_open_plugin":
		return itemsfilter.NewCreativeOpenPluginFilter(), nil
	case "channel_limit":
		db, err := advertiserchannellimitdb.NewApolloDB()
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfilter.NewChannelLimitFilter(db), nil
	case "rta_advertiser":
		cache, err := r.GetRtaConfigCache(opt.RtaConfigCache)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfilter.NewRtaAdvertiserFilter(cache), nil
	default:
		return itemsfilter.NewAllFilter(res.Name, r.GetFunc()(res.Driver)), nil
	}
}

func (r *Resource) GetFunc() func(driver string) itemsfilter.FilterFunc {
	i := map[string]itemsfilter.FilterFunc{
		"valid":             itemsfilter.ValidFilter,
		"search_valid":      itemsfilter.SearchValidFilter,
		"minbid":            itemsfilter.MinBidFilter,
		"os":                itemsfilter.OSFilter,
		"gender":            itemsfilter.GenderFilter,
		"location":          itemsfilter.LocationFilter,
		"age":               itemsfilter.AgeFilter,
		"time":              itemsfilter.TimeFilter,
		"advertiser":        itemsfilter.AdvertiserFilter,
		"plugin_relation":   itemsfilter.PluginRelationFilter,
		"media_type":        itemsfilter.MediaTypeFilter,
		"plugin_domain":     itemsfilter.PluginDomainFilter,
		"orientation_crowd": itemsfilter.OrientationCrowdFilter,
		"exclude_crowd":     itemsfilter.ExcludeCrowdFilter,
		"frequency":         itemsfilter.FrequencyFilter,
		"recruit_tracks":    itemsfilter.RecruitTracksFilter,
		"search_word":       itemsfilter.SearchWordFilter,
		"advertiser_target": itemsfilter.AdvertiserTargetFilter,
	}

	return func(driver string) itemsfilter.FilterFunc {
		return i[driver]
	}
}

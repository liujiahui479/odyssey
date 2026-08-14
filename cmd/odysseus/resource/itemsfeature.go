package resource

import (
	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/bidlogic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/billinglogic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/cmstlogic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/pluginlogic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/predictlogic"
)

func (r *Resource) GetItemsFeature(name string) (common.ItemsFeature, error) {
	itemsFeature, ok := r.ItemsFeature[name]
	if ok {
		return itemsFeature, nil
	}
	opt, ok := lo.Find(r.options.ItemsFeature, func(opt options.Resource[options.ItemsFeature]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	itemsFeature, err = r.NewItemsFeature(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.ItemsFeature[name] = itemsFeature
	return itemsFeature, nil
}

func (r *Resource) NewItemsFeature(res options.Resource[options.ItemsFeature]) (common.ItemsFeature, error) {
	opt := res.Options
	switch res.Driver {
	case "material-group":
		mgKV, err := r.GetMaterialGroupKV(opt.MaterialGroupKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		auditKV, err := r.GetMaterialGroupKV(opt.AuditMaterialGroupKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewMaterialGroup(mgKV, auditKV, opt.NoArticleImageChannels), nil
	case "material-stats":
		kv, err := r.GetMaterialStatsKV(opt.MaterialStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewMaterialStats(kv), nil
	case "content-score":
		kv, err := r.GetContentScoreKV(opt.ContentScoreKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewContentScoreStat(kv), nil
	case "content-stats":
		kv, err := r.GetContentStatsKV(opt.ContentStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.DefaultContentStats(kv), nil
	case "content-stats-no-ctr":
		kv, err := r.GetContentStatsKV(opt.ContentStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NoDefaultCtrContentStats(kv), nil
	case "expected-cpa":
		kv, err := r.GetCpaKV(opt.CpaKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewCPA(kv), nil
	case "cust":
		kv, err := r.GetCustKV(opt.CustKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewCustID(kv), nil
	case "pctr-adjust":
		return itemsfeature.NewPCtrAdjust(opt.Ratio), nil
	case "content-predict-score":
		kv, err := r.GetContentPredictScoreKV(opt.ContentPredictScoreKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewContentPredictScore(kv), nil
	case "creative-today-stats":
		kv, err := r.GetCreativeTodayStatsKV(opt.CreativeTodayStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return cmstlogic.NewCreativeTodayStats(kv, opt.MaxJfb), nil
	case "creative-bf":
		kv, err := r.GetCreativeBudgetFactorKV(opt.CreativeBudgetFactorKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return cmstlogic.NewBudgetFactor(kv), nil
	case "thompson-sampling":
		return itemsfeature.NewThompsonRanker(itemsfeature.RankerTypeMaterial), nil
	case "predictor":
		p, err := r.GetPredictor(opt.Predictor)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return predictlogic.NewPredictor(p, opt.Model, opt.Timeout, false), nil
	case "cvr-predictor":
		p, err := r.GetPredictor(opt.Predictor)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return predictlogic.NewPredictor(p, opt.Model, opt.Timeout, true), nil
	case "paginator":
		p, err := r.GetItemsFeature(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewPaginator(p, opt.PageSize), nil
	case "abtest":
		defaultRanker, err := r.GetItemsFeature(opt.DefaultRanker)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		strategies := make([]itemsfeature.ExpStrategy, 0, len(opt.Strategies))
		for _, s := range opt.Strategies {
			feat, err := r.GetItemsFeature(s.Ranker)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			strategies = append(strategies, itemsfeature.ExpStrategy{Value: s.Value, Ranker: feat})
		}
		return itemsfeature.NewExperiment(opt.Scene, opt.Group, defaultRanker, strategies), nil
	case "creative-stats":
		kv, err := r.GetCreativeStatsKV(opt.CreativeStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewCreativeStats(kv), nil
	case "content-feature":
		kv, err := r.GetContentFeatureKV(opt.ContentFeatureKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewZFeatureContentFetcher(kv), nil
	case "feature-logger":
		kv, err := r.GetFeatureSetKV(opt.FeatureSetKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewFeatureLogger(opt.SampleSize, kv), nil
	case "logger-balancer":
		logger1, err := r.GetItemsFeature(opt.Logger1)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		logger2, err := r.GetItemsFeature(opt.Logger2)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		logger3, err := r.GetItemsFeature(opt.Logger3)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewLoggerBalancer(opt.SplitPercent, logger1, logger2, logger3), nil
	case "zplus-bid-offline":
		return bidlogic.NewZplusBidOffline(), nil
	case "search-bid":
		kv, err := r.GetCreativeAvgCPCKV(opt.CreativeAvgCPCKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return bidlogic.NewSearchBid(kv, opt.SearchCPCMinBidPrice, opt.SearchOCPXMinBidPrice, true), nil
	case "search-bid-new":
		kv, err := r.GetCreativeAvgCPCKV(opt.CreativeAvgCPCKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return bidlogic.NewSearchBid(kv, opt.SearchCPCMinBidPrice, opt.SearchOCPXMinBidPrice, false), nil
	case "discount":
		return bidlogic.NewDiscount(), nil
	case "ecpc":
		kv, err := r.GetContentPredictScoreKV(opt.ContentPredictScoreKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return bidlogic.NewEcpc(kv, opt.UpperBounder, opt.LowerBounder, opt.PctrExpo, opt.PfrExpo, opt.ShouldNormal), nil
	case "ecpm-boost":
		return bidlogic.NewEcpmBoost(), nil
	case "bonus-bulling":
		db, err := r.GetDatabase(opt.Mysql)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return billinglogic.NewBonusBulling(db, opt.ReloadInterval)
	case "first-billing":
		db, err := r.GetDatabase(opt.Mysql)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return billinglogic.NewFirstBidBilling(db, opt.ReloadInterval, opt.SearchOCPXMinBidPrice)
	case "query-seg":
		nlp, err := r.GetNLPLocalService(opt.NlpLocalService)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv, err := r.GetSearchQuerySegKV(opt.SearchQuerySegKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsfeature.NewContentCosSimilarity(nlp, kv), nil
	case "creative-bid-boost":
		kv, err := r.GetCreativeBidBoostKV(opt.CreativeBidBoostKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return bidlogic.NewBidBoostFeature(kv, opt.DefaultBidBoost), nil
	case "creative-deep":
		kv1, err := r.GetCreativeDeepKV(opt.CreativeDeepKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv2, err := r.GetCreativeDeepUserKV(opt.CreativeDeepUserKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return bidlogic.NewCreativeDeepFeature(kv1, kv2), nil
	case "bid-boost":
		return bidlogic.NewBidBoost(opt.LowerBounder, opt.UpperBounder, opt.PctrExpo, opt.PcvrExpo, opt.PDeepUserExpo, opt.PDeepExpo), nil
	case "bid-boost-plugin":
		return bidlogic.NewBidBoostForPlugin(opt.PosBidBoost), nil
	case "creative-open-plugin":
		kv, err := r.GetCreativeOpenPluginKV(opt.CreativeOpenPluginKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginlogic.NewCreativeOpenPluginID(kv), nil
	case "creative-plugin":
		kv, err := r.GetCreativePluginKV(opt.CreativePluginKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginlogic.NewCreativePluginID(kv), nil
	case "plugin-act":
		kv, err := r.GetPluginActKV(opt.PluginActKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginlogic.NewPluginAct(kv), nil
	case "plugin-ranker":
		return itemsfeature.NewThompsonRanker(itemsfeature.RankerTypePlugin), nil
	case "plugin-material":
		kv, err := r.GetPluginMatKV(opt.PluginMatKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginlogic.NewPluginMaterialFeature(kv), nil
	case "plugin-preroll-bid":
		return bidlogic.NewPluginPreroollBid(), nil
	}
	return nil, unknownDriverError(res.Driver)
}

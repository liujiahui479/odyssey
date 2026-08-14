package resource

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	towerModel "git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	fSU "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
	"github.com/chenyanchen/db"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/actionstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/cmstdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentactiondb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentchannelactiondb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentfeaturedb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentpredictscoredb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentscoredb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/cpadb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/creativeavgcpcdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/creativebidboostdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/creativestatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/crowddb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/custdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/deviceactionstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/devicechannelactionstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/dmpdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/ecpmdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/featuresetdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/forwarddb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/indexdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/itemsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/lastcontentsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/loginuseractiondb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/materialgroupdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/materialstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/pctcvrdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/pluginprerolldb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/searchqueryembdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/searchquerysegdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/tagdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/unaudititemsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/userfeaturedb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/userspamactionstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

const (
	kvDriverMap          = "map"
	kvDriverCache        = "cache"
	kvDriverRedis        = "redis"
	kvDriverSingleFlight = "single-flight"
)

func (r *Resource) GetCreativeKV(name string) (db.KV[string, *model.CreativeInfo], error) {
	kv, ok := r.CreativeKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewCreativeKV(opt)
	r.CreativeKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeKV(res options.Resource[options.KV]) (db.KV[string, *model.CreativeInfo], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverMap:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}

		return forwarddb.NewForward[string, *model.CreativeInfo](rdb, nil, opt, nil)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, *model.CreativeInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetRecallKV(name string) (db.KV[string, macro.ItemList], error) {
	kv, ok := r.RecallKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.RecallKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewRecallKV(opt)
	r.RecallKV[name] = kv
	return kv, err
}

func (r *Resource) NewRecallKV(res options.Resource[options.KV]) (db.KV[string, macro.ItemList], error) {
	opt := res.Options
	rdb, err := r.GetRedis(opt.Redis)
	if err != nil {
		return nil, createResourceError(res.Name, err)
	}
	switch res.Driver {
	case "all":
		recallKVs := make([]db.KV[string, macro.ItemList], len(opt.SourceList))
		for i, src := range opt.SourceList {
			kv, err := r.GetRecallKV(src)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			recallKVs[i] = kv
		}
		return itemsdb.NewRALL(rdb, opt, recallKVs)
	case "lowBudget":
		recallKVs := make([]db.KV[string, macro.ItemList], len(opt.SourceList))
		for i, src := range opt.SourceList {
			kv, err := r.GetRecallKV(src)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			recallKVs[i] = kv
		}
		return itemsdb.NewRLowBudget(rdb, opt, recallKVs)
	case "whitelist":
		return itemsdb.NewRWhitelist(rdb, opt)
	case "bidBoost":
		return itemsdb.NewRBidBoost(rdb, opt)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeStatsKV(name string) (db.KV[int64, map[string]string], error) {
	kv, ok := r.CreativeStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewCreativeStatsKV(opt)
	r.CreativeStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeStatsKV(res options.Resource[options.KV]) (db.KV[int64, map[string]string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return creativestatsdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, map[string]string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetCreativeStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetLBCreativeKV(name string) (db.KV[int64, *model.LBCreativeInfo], error) {
	kv, ok := r.LBCreativeKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.LBCreativeKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewLBCreativeKV(opt)
	r.LBCreativeKV[name] = kv
	return kv, err
}

func (r *Resource) NewLBCreativeKV(res options.Resource[options.KV]) (db.KV[int64, *model.LBCreativeInfo], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverMap:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		pubSub, err := r.GetPubsubRedis(opt.PubSub)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv, err := forwarddb.NewForward(rdb, pubSub, opt, forwarddb.UpdateLowBudget)
		return kv, err
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, *model.LBCreativeInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.GetLBCreativeKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetPromotionKV(name string) (db.KV[string, *model.PromotionInfo], error) {
	kv, ok := r.PromotionKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.PromotionKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewPromotionKV(opt)
	r.PromotionKV[name] = kv

	return kv, err
}

func (r *Resource) NewPromotionKV(res options.Resource[options.KV]) (db.KV[string, *model.PromotionInfo], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverMap:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		pubSub, err := r.GetPubsubRedis(opt.PubSub)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv, err := forwarddb.NewForward(rdb, pubSub, opt, forwarddb.UpdateBudget)
		return kv, err
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, *model.PromotionInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.GetPromotionKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetContentKV(name string) (db.KV[string, []string], error) {
	kv, ok := r.ContentKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewContentKV(opt)
	r.ContentKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentKV(res options.Resource[options.KV]) (db.KV[string, []string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverMap:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}

		return forwarddb.NewContent[string, []string](rdb, opt)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, []string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCPKV(name string) (db.KV[towerModel.FrameUniqueID, []*promotion.CreativePromotion], error) {
	kv, ok := r.CPKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CPKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewCPKV(opt)
	r.CPKV[name] = kv
	return kv, err
}

func (r *Resource) NewCPKV(res options.Resource[options.KV]) (db.KV[towerModel.FrameUniqueID, []*promotion.CreativePromotion], error) {
	opt := res.Options
	if res.Driver == kvDriverMap {
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}

		mdb, err := r.GetDatabase(opt.Mysql)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		sqldb, err := mdb.DB()
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv := indexdb.NewCpDB[towerModel.FrameUniqueID, []*promotion.CreativePromotion](indexdb.NewIndexLoader(rdb, sqldb))
		return kv, nil
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetMaterialGroupKV(name string) (db.KV[materialgroupdb.Key, []*model.Material], error) {
	kv, ok := r.MaterialGroupKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.MaterialGroupKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewMaterialGroupKV(opt)
	r.MaterialGroupKV[name] = kv
	return kv, err
}

func (r *Resource) NewMaterialGroupKV(res options.Resource[options.KV]) (
	db.KV[materialgroupdb.Key, []*model.Material], error,
) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return materialgroupdb.NewRedisKV(rdb), nil
	case "redis-audit":
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return materialgroupdb.NewRedisKVAudit(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[materialgroupdb.Key, []*model.Material](res.Name, opt.Cache, nil)
		}
		src, err := r.GetMaterialGroupKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetMaterialGroupKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCpaKV(name string) (db.KV[int64, int64], error) {
	kv, ok := r.CpaKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CpaKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewCpaKV(opt)
	r.CpaKV[name] = kv
	return kv, err
}

func (r *Resource) NewCpaKV(res options.Resource[options.KV]) (db.KV[int64, int64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return cpadb.NewExpectedCPARedis(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, int64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCpaKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetCpaKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetMaterialStatsKV(name string) (db.KV[materialstatsdb.Key, map[string]string], error) {
	kv, ok := r.MaterialStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.MaterialStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewMaterialStatsKV(opt)
	r.MaterialStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewMaterialStatsKV(res options.Resource[options.KV]) (db.KV[materialstatsdb.Key, map[string]string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return materialstatsdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[materialstatsdb.Key, map[string]string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetMaterialStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetMaterialStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCustKV(name string) (db.KV[int64, float64], error) {
	kv, ok := r.CustKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CustKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	kv, err = r.NewCustKV(opt)
	r.CustKV[name] = kv
	return kv, err
}

func (r *Resource) NewCustKV(res options.Resource[options.KV]) (db.KV[int64, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return custdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCustKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetCustKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetContentActionKV(name string) (db.KV[string, *fSC.ActionStats], error) {
	kv, ok := r.ContentActionKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentActionKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewContentActionKV(opt)
	r.ContentActionKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentActionKV(res options.Resource[options.KV]) (db.KV[string, *fSC.ActionStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return contentactiondb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, *fSC.ActionStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentActionKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetContentActionKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetContentChannelActionKV(name string) (db.KV[string, []*fSC.ChannelActionStats], error) {
	kv, ok := r.ContentChannelActionKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentChannelActionKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewContentChannelActionKV(opt)
	r.ContentChannelActionKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentChannelActionKV(res options.Resource[options.KV]) (db.KV[string, []*fSC.ChannelActionStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return contentchannelactiondb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, []*fSC.ChannelActionStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentChannelActionKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetContentChannelActionKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetContentScoreKV(name string) (db.KV[contentdb.Key, *model.ScoreStats], error) {
	kv, ok := r.ContentScoreKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentScoreKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewContentScoreKV(opt)
	r.ContentScoreKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentScoreKV(res options.Resource[options.KV]) (db.KV[contentdb.Key, *model.ScoreStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return contentscoredb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[contentdb.Key, *model.ScoreStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentScoreKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetContentScoreKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetContentStatsKV(name string) (db.KV[string, *model.ContentStats], error) {
	kv, ok := r.ContentStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewContentStatsKV(opt)
	r.ContentStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentStatsKV(res options.Resource[options.KV]) (db.KV[string, *model.ContentStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return contentstatsdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, *model.ContentStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetContentStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUserFeatureKV(name string) (db.KV[userfeaturedb.Key, *feature.UserInfo], error) {
	kv, ok := r.userFeatureKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UserFeatureKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUserFeatureKV(opt)
	r.userFeatureKV[name] = kv
	return kv, err
}

func (r *Resource) NewUserFeatureKV(res options.Resource[options.KV]) (db.KV[userfeaturedb.Key, *feature.UserInfo], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		client, err := r.GetZFeatureService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return userfeaturedb.NewServiceKV(client, opt.Timeout), nil
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		featureKV, err := r.GetUserFeatureKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return userfeaturedb.NewRedisKV(
			rdb,
			func(k userfeaturedb.Key) string {
				return fmt.Sprintf("sceneCode:%s:itemKey:%d", k.SceneCode, k.ID)
			},
			featureKV,
			opt.TTL,
		)
	case kvDriverSingleFlight:
		src, err := r.GetUserFeatureKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[userfeaturedb.Key, *feature.UserInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUserFeatureKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetActionStatsKV(name string) (db.KV[actionstatsdb.Key, *fSC.ActionStats], error) {
	kv, ok := r.ActionStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ActionStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewActionStatsKV(opt)
	r.ActionStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewActionStatsKV(res options.Resource[options.KV]) (db.KV[actionstatsdb.Key, *fSC.ActionStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return actionstatsdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[actionstatsdb.Key, *fSC.ActionStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetActionStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetECPMKV(name string) (db.KV[int64, model.ECPMThreshold], error) {
	kv, ok := r.ECPMKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ECPMKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewECPMKV(opt)
	r.ECPMKV[name] = kv
	return kv, err
}

func (r *Resource) NewECPMKV(res options.Resource[options.KV]) (db.KV[int64, model.ECPMThreshold], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return ecpmdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, model.ECPMThreshold](res.Name, opt.Cache, nil)
		}
		src, err := r.GetECPMKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetPCtCvrKV(name string) (db.KV[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold], error) {
	kv, ok := r.PCtCvrKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.PCtCvrKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewPCtCvrKV(opt)
	r.PCtCvrKV[name] = kv
	return kv, err
}

func (r *Resource) NewPCtCvrKV(res options.Resource[options.KV]) (db.KV[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pctcvrdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold](res.Name, opt.Cache, nil)
		}
		src, err := r.GetPCtCvrKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetLastContentsKV(name string) (db.KV[lastcontentsdb.Key, *fSU.UserLastContents], error) {
	kv, ok := r.LastContentsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.LastContentsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewLastContentsKV(opt)
	r.LastContentsKV[name] = kv
	return kv, err
}

func (r *Resource) NewLastContentsKV(res options.Resource[options.KV]) (db.KV[lastcontentsdb.Key, *fSU.UserLastContents], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return lastcontentsdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[lastcontentsdb.Key, *fSU.UserLastContents](res.Name, opt.Cache, nil)
		}
		src, err := r.GetLastContentsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetDeviceActionStatsKV(name string) (db.KV[string, *fSC.ActionStats], error) {
	kv, ok := r.DeviceActionStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.DeviceActionStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewDeviceActionStatsKV(opt)
	r.DeviceActionStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewDeviceActionStatsKV(res options.Resource[options.KV]) (db.KV[string, *fSC.ActionStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return deviceactionstatsdb.NewRedisKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetDeviceActionStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, *fSC.ActionStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetDeviceActionStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetDeviceChannelActionStatsKV(name string) (db.KV[string, []*fSC.ChannelActionStats], error) {
	kv, ok := r.DeviceChannelActionStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.DeviceChannelActionStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewDeviceChannelActionStatsKV(opt)
	r.DeviceChannelActionStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewDeviceChannelActionStatsKV(res options.Resource[options.KV]) (db.KV[string, []*fSC.ChannelActionStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return devicechannelactionstatsdb.NewRedisKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetDeviceChannelActionStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, []*fSC.ChannelActionStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetDeviceChannelActionStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUserSpamActionStatsKV(name string) (db.KV[int64, *fSU.SpamActionStats], error) {
	kv, ok := r.UserSpamActionStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UserSpamActionStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUserSpamActionStatsKV(opt)
	r.UserSpamActionStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewUserSpamActionStatsKV(res options.Resource[options.KV]) (db.KV[int64, *fSU.SpamActionStats], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return userspamactionstatsdb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, *fSU.SpamActionStats](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUserSpamActionStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetDmpKV(name string) (db.KV[dmpdb.Key, *dmp_user_thrift.UserProfile], error) {
	kv, ok := r.DmpKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.DmpKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewDmpKV(opt)
	r.DmpKV[name] = kv
	return kv, err
}

func (r *Resource) NewDmpKV(res options.Resource[options.KV]) (db.KV[dmpdb.Key, *dmp_user_thrift.UserProfile], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		service, err := r.GetDmpService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return dmpdb.NewRPCKV(service), nil
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		dmpKV, err := r.GetDmpKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return dmpdb.NewRedisKV(
			rdb,
			func(k dmpdb.Key) string {
				return fmt.Sprintf("up:m:%d:o:%d", k.MemberID, k.OneID)
			},
			dmpKV,
			opt.TTL,
		)
	case kvDriverSingleFlight:
		src, err := r.GetDmpKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[dmpdb.Key, *dmp_user_thrift.UserProfile](res.Name, opt.Cache, nil)
		}
		src, err := r.GetDmpKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCrowdKV(name string) (db.KV[int64, []int64], error) {
	kv, ok := r.CrowdKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CrowdKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCrowdKV(opt)
	r.CrowdKV[name] = kv
	return kv, err
}

func (r *Resource) NewCrowdKV(res options.Resource[options.KV]) (db.KV[int64, []int64], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		service, err := r.GetDmpProdService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return crowddb.NewRPCKV(service, opt.Timeout), nil
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		crowdKV, err := r.GetCrowdKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return crowddb.NewRedisKV(
			rdb,
			func(k int64) string {
				return fmt.Sprintf("up:prod:m:%d", k)
			},
			crowdKV,
			opt.TTL,
		)
	case kvDriverSingleFlight:
		src, err := r.GetCrowdKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, []int64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCrowdKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUserTagKV(name string) (db.KV[int64, *tagdb.UserTagProfile], error) {
	kv, ok := r.UserTagKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UserTagKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUserTagKV(opt)
	r.UserTagKV[name] = kv
	return kv, err
}

func (r *Resource) NewUserTagKV(res options.Resource[options.KV]) (db.KV[int64, *tagdb.UserTagProfile], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		service, err := r.GetTagCoreService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return tagdb.NewRPCKV(service), nil
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		userTagKV, err := r.GetUserTagKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return tagdb.NewRedisKV(
			rdb,
			func(k int64) string {
				return fmt.Sprintf("up:tag:m:%d", k)
			},
			userTagKV,
			opt.TTL,
		)
	case kvDriverSingleFlight:
		src, err := r.GetUserTagKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, *tagdb.UserTagProfile](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUserTagKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetContentFeatureKV(name string) (db.KV[contentdb.Key, feature.ContentInfo], error) {
	kv, ok := r.ContentFeatureKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentFeatureKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewContentFeatureKV(opt)
	r.ContentFeatureKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentFeatureKV(res options.Resource[options.KV]) (db.KV[contentdb.Key, feature.ContentInfo], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		actionStatsKV, err := r.GetContentActionKV(opt.ActionStatsKV)
		if err != nil {
			return nil, createResourceError(opt.ActionStatsKV, err)
		}
		channelActionStatsKV, err := r.GetContentChannelActionKV(opt.ChannelActionStatsKV)
		if err != nil {
			return nil, createResourceError(opt.ChannelActionStatsKV, err)
		}
		client, err := r.GetZFeatureService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return contentfeaturedb.NewRPC(client, opt.SceneCode, opt.Timeout, actionStatsKV, channelActionStatsKV), nil
	case kvDriverSingleFlight:
		src, err := r.GetContentFeatureKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[contentdb.Key, feature.ContentInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentFeatureKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetFeatureSetKV(name string) (db.KV[featuresetdb.Key, *feature.FeatureSet], error) {
	kv, ok := r.FeatureSetKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.FeatureSetKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewFeatureSetKV(opt)
	r.FeatureSetKV[name] = kv
	return kv, err
}

func (r *Resource) NewFeatureSetKV(res options.Resource[options.KV]) (db.KV[featuresetdb.Key, *feature.FeatureSet], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return featuresetdb.NewRedisKV(rdb, opt.TTL), nil
	default:
		return nil, unknownDriverError(res.Driver)
	}
}

func (r *Resource) GetContentPredictScoreKV(name string) (db.KV[string, float64], error) {
	kv, ok := r.ContentPredictScoreKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.ContentPredictScoreKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewContentPredictScoreKV(opt)
	r.ContentPredictScoreKV[name] = kv
	return kv, err
}

func (r *Resource) NewContentPredictScoreKV(res options.Resource[options.KV]) (db.KV[string, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return contentpredictscoredb.NewRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetContentPredictScoreKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetContentPredictScoreKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeTodayStatsKV(name string) (db.KV[cmstdb.Key, map[string]string], error) {
	kv, ok := r.CreativeTodayStatsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeTodayStatsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeTodayStatsKV(opt)
	r.CreativeTodayStatsKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeTodayStatsKV(res options.Resource[options.KV]) (db.KV[cmstdb.Key, map[string]string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return cmstdb.NewCreativeStatsRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[cmstdb.Key, map[string]string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeTodayStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetCreativeTodayStatsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeBudgetFactorKV(name string) (db.KV[cmstdb.Key, float64], error) {
	kv, ok := r.CreativeBudgetFactorKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeBudgetFactorKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeBudgetFactorKV(opt)
	r.CreativeBudgetFactorKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeBudgetFactorKV(res options.Resource[options.KV]) (db.KV[cmstdb.Key, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return cmstdb.NewBudgetFactorRedisKV(rdb), nil
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[cmstdb.Key, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeBudgetFactorKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.GetCreativeBudgetFactorKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetSearchQeuryEmbKV(name string) (db.KV[string, []float64], error) {
	kv, ok := r.SearchQueryEmbKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.SearchQueryEmbKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewSearchQeuryEmbKV(opt)
	r.SearchQueryEmbKV[name] = kv
	return kv, err
}

func (r *Resource) NewSearchQeuryEmbKV(res options.Resource[options.KV]) (db.KV[string, []float64], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		client, err := r.GetQueryToEmbService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return searchqueryembdb.NewRelServiceKV(client, opt.Timeout), nil
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv, err := r.GetSearchQeuryEmbKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return searchqueryembdb.NewRedisKV(
			rdb,
			func(k string) string {
				return fmt.Sprintf("searchQuery:%s", k)
			},
			kv,
			opt.TTL,
		)
	case kvDriverSingleFlight:
		src, err := r.GetSearchQeuryEmbKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, []float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetSearchQeuryEmbKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeAvgCPCKV(name string) (db.KV[int64, float64], error) {
	kv, ok := r.CreativeAvgCPCKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeAvgCPCKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeAvgCPCKV(opt)
	r.CreativeAvgCPCKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeAvgCPCKV(res options.Resource[options.KV]) (db.KV[int64, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return creativeavgcpcdb.NewRedisKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetCreativeAvgCPCKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeAvgCPCKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUnauditItemsKV(name string) (db.KV[int64, map[string]bool], error) {
	kv, ok := r.UnauditItemsKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UnauditItemsKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUnauditItemsKV(opt)
	r.UnauditItemsKV[name] = kv
	return kv, err
}

func (r *Resource) NewUnauditItemsKV(res options.Resource[options.KV]) (db.KV[int64, map[string]bool], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return unaudititemsdb.NewRedisKV(rdb, opt)
	case kvDriverSingleFlight:
		src, err := r.GetUnauditItemsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, map[string]bool](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUnauditItemsKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetSearchQuerySegKV(name string) (db.KV[string, []string], error) {
	kv, ok := r.SearchQuerySegKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.SearchQuerySegKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewSearchQeurySegKV(opt)
	r.SearchQuerySegKV[name] = kv
	return kv, err
}

func (r *Resource) NewSearchQeurySegKV(res options.Resource[options.KV]) (db.KV[string, []string], error) {
	opt := res.Options
	switch res.Driver {
	case "rpc":
		client, err := r.GetNLPLocalService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return searchquerysegdb.NewLocalService(client, opt.Timeout), nil
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		kv, err := r.GetSearchQuerySegKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return searchquerysegdb.NewRedisKV(
			rdb,
			func(k string) string {
				return fmt.Sprintf("searchQuerySeg:%s", k)
			},
			kv,
			opt.TTL,
		)
	case kvDriverSingleFlight:
		src, err := r.GetSearchQuerySegKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, []string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetSearchQuerySegKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeBidBoostKV(name string) (db.KV[int64, float64], error) {
	kv, ok := r.CreativeBidBoostKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeBidBoostKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeBidBoostKV(opt)
	r.CreativeBidBoostKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeBidBoostKV(res options.Resource[options.KV]) (db.KV[int64, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return creativebidboostdb.NewRedisKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetCreativeBidBoostKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeBidBoostKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeDeepKV(name string) (db.KV[int64, float64], error) {
	kv, ok := r.CreativeDeepKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeDeepKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeDeepKV(opt)
	r.CreativeDeepKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeDeepKV(res options.Resource[options.KV]) (db.KV[int64, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return creativebidboostdb.NewDeepKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetCreativeDeepKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeDeepKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeDeepUserKV(name string) (db.KV[creativebidboostdb.Key, float64], error) {
	kv, ok := r.CreativeDeepUserKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeDeepUserKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeDeepUserKV(opt)
	r.CreativeDeepUserKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeDeepUserKV(res options.Resource[options.KV]) (db.KV[creativebidboostdb.Key, float64], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return creativebidboostdb.NewDeepUserKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetCreativeDeepUserKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[creativebidboostdb.Key, float64](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeDeepUserKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativePluginKV(name string) (db.KV[int64, []string], error) {
	kv, ok := r.CreativePluginKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativePluginKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativePluginKV(opt)
	r.CreativePluginKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativePluginKV(res options.Resource[options.KV]) (db.KV[int64, []string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginprerolldb.NewCreativePluginKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetCreativePluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, []string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativePluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetCreativeOpenPluginKV(name string) (db.KV[int64, bool], error) {
	kv, ok := r.CreativeOpenPluginKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.CreativeOpenPluginKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewCreativeOpenPluginKV(opt)
	r.CreativeOpenPluginKV[name] = kv
	return kv, err
}

func (r *Resource) NewCreativeOpenPluginKV(res options.Resource[options.KV]) (db.KV[int64, bool], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginprerolldb.NewCreativeOpenPluginKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetCreativeOpenPluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, bool](res.Name, opt.Cache, nil)
		}
		src, err := r.GetCreativeOpenPluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUserClickContentKV(name string) (db.KV[int64, map[string]struct{}], error) {
	kv, ok := r.UserClickContentKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UserClickContentKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUserClickContentKV(opt)
	r.UserClickContentKV[name] = kv
	return kv, err
}

func (r *Resource) NewUserClickContentKV(res options.Resource[options.KV]) (db.KV[int64, map[string]struct{}], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return loginuseractiondb.NewHistoryContents(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetUserClickContentKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, map[string]struct{}](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUserClickContentKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUserClickPluginKV(name string) (db.KV[int64, map[string]struct{}], error) {
	kv, ok := r.UserClickPluginKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UserClickPluginKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUserClickPluginKV(opt)
	r.UserClickPluginKV[name] = kv
	return kv, err
}

func (r *Resource) NewUserClickPluginKV(res options.Resource[options.KV]) (db.KV[int64, map[string]struct{}], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return loginuseractiondb.NewHistoryPluginIDs(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetUserClickPluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, map[string]struct{}](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUserClickPluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetUserConvPluginKV(name string) (db.KV[int64, map[string]struct{}], error) {
	kv, ok := r.UserConvPluginKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.UserConvPluginKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewUserConvPluginKV(opt)
	r.UserConvPluginKV[name] = kv
	return kv, err
}

func (r *Resource) NewUserConvPluginKV(res options.Resource[options.KV]) (db.KV[int64, map[string]struct{}], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return loginuseractiondb.NewHistoryConvPluginIDs(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetUserConvPluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[int64, map[string]struct{}](res.Name, opt.Cache, nil)
		}
		src, err := r.GetUserConvPluginKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetPluginActKV(name string) (db.KV[string, string], error) {
	kv, ok := r.PluginActKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.PluginActKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewPluginActKV(opt)
	r.PluginActKV[name] = kv
	return kv, err
}

func (r *Resource) NewPluginActKV(res options.Resource[options.KV]) (db.KV[string, string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginprerolldb.NewPluginActKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetPluginActKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, string](res.Name, opt.Cache, nil)
		}
		src, err := r.GetPluginActKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetPluginMatKV(name string) (db.KV[string, []*model.Material], error) {
	kv, ok := r.PluginMatKV[name]
	if ok {
		return kv, nil
	}
	opt, ok := lo.Find(r.options.PluginMatKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	kv, err := r.NewPluginMatKV(opt)
	r.PluginMatKV[name] = kv
	return kv, err
}

func (r *Resource) NewPluginMatKV(res options.Resource[options.KV]) (db.KV[string, []*model.Material], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return pluginprerolldb.NewPluginMaterialKV(rdb), nil
	case kvDriverSingleFlight:
		src, err := r.GetPluginMatKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return db.NewSingleFlightKV(src)
	case kvDriverCache:
		if opt.Source == "" {
			return options.NewCache[string, []*model.Material](res.Name, opt.Cache, nil)
		}
		src, err := r.GetPluginMatKV(opt.Source)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return options.NewCache(res.Name, opt.Cache, src)
	}
	return nil, unknownDriverError(res.Driver)
}

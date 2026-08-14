package resource

import (
	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/globalfeature"
)

func (r *Resource) GetGlobalFeature(name string) (common.GlobalFeature, error) {
	feature, ok := r.GlobalFeature[name]
	if ok {
		return feature, nil
	}
	opt, ok := lo.Find(r.options.GlobalFeature, func(opt options.Resource[options.GlobalFeature]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	feature, err = r.NewGlobalFeature(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.GlobalFeature[name] = feature
	return feature, nil
}

func (r *Resource) NewGlobalFeature(res options.Resource[options.GlobalFeature]) (common.GlobalFeature, error) {
	opt := res.Options
	switch res.Driver {
	case "dmp":
		kv, err := r.GetDmpKV(opt.DmpKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewUserFeat(kv)
	case "crowd":
		kv, err := r.GetCrowdKV(opt.CrowdKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewCrowdFeat(kv)
	case "user-tag":
		kv, err := r.GetUserTagKV(opt.UserTagKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewUserTagFeat(kv)
	case "abtest":
		return globalfeature.NewABTest(opt.Experiments)
	case "user-feature":
		kv, err := r.GetUserFeatureKV(opt.UserFeatureKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewZFeature(kv)
	case "action-stats":
		kv, err := r.GetActionStatsKV(opt.ActionStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewActionStats(kv)
	case "user-spam-action-stats":
		kv, err := r.GetUserSpamActionStatsKV(opt.UserSpamActionStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewUserSpamActionStats(kv)
	case "last-contents":
		kv, err := r.GetLastContentsKV(opt.LastContentsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewLastContents(kv)
	case "device-action-stats":
		kv, err := r.GetDeviceActionStatsKV(opt.DeviceActionStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewDeviceActionStats(kv)
	case "device-channel-action-stats":
		kv, err := r.GetDeviceChannelActionStatsKV(opt.DeviceChannelActionStatsKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewDeviceChannelActionStats(kv)
	case "material-alpha-beta":
		rdb, err := r.GetRedis(opt.Redis)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewMaterialDisMeta(rdb), nil
	case "channel-avg-lambda":
		kv, err := r.GetContentPredictScoreKV(opt.ContentPredictScoreKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewChannelAvgLambda(kv, opt.LambdaRatio), nil
	case "query-to-emb":
		kv, err := r.GetSearchQeuryEmbKV(opt.SearchQueryEmbKV)
		if err != nil {
			return nil, resourceNotFoundError(opt.SearchQueryEmbKV)
		}
		return globalfeature.NewSearchQueryToEmb(kv), nil
	case "request-log":
		kp, err := r.GetKafkaProducer(opt.Kafka)
		if err != nil {
			return nil, resourceNotFoundError(opt.Kafka)
		}
		return globalfeature.NewRequestLog(kp)
	case "st-request-log":
		kp, err := r.GetKafkaProducer(opt.Kafka)
		if err != nil {
			return nil, resourceNotFoundError(opt.Kafka)
		}
		return globalfeature.NewStRequestLog(kp)
	case "query-seg":
		c, err := r.GetSearchQuerySegKV(opt.SearchQuerySegKV)
		if err != nil {
			return nil, resourceNotFoundError(opt.SearchQuerySegKV)
		}
		return globalfeature.NewSearchQuerySeg(c), nil
	case "user-click-content":
		contentKV, err := r.GetUserClickContentKV(opt.UserClickContentKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		clickPluginKV, err := r.GetUserClickPluginKV(opt.UserClickPluginKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		convPluginKV, err := r.GetUserConvPluginKV(opt.UserConvPluginKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return globalfeature.NewUserActForPlugin(contentKV, clickPluginKV, convPluginKV), nil
	}
	return nil, unknownDriverError(res.Driver)
}

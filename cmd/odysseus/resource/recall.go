package resource

import (
	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/recall"
)

func (r *Resource) GetRecall(name string) (common.Recall, error) {
	recaller, ok := r.Recall[name]
	if ok {
		return recaller, nil
	}
	opt, ok := lo.Find(r.options.Recall, func(opt options.Resource[options.Recall]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	recaller, err = r.NewRecall(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}

	recaller = recall.NewTelemetryRecaller(recaller)

	r.Recall[name] = recaller
	return recaller, nil
}

func (r *Resource) NewRecall(res options.Resource[options.Recall]) (common.Recall, error) {
	opt := res.Options
	switch res.Driver {
	case "fixed":
		return recall.NewFixedRecaller(), nil
	case "all":
		recallKV, err := r.GetRecallKV(opt.RecallKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return recall.NewAll(recallKV)
	case "lowBudget":
		recallKV, err := r.GetRecallKV(opt.RecallKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return recall.NewLowBudgetRecaller(opt.RawSize, recallKV)
	case "whiteList":
		recallKV, err := r.GetRecallKV(opt.RecallKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return recall.NewWhiteListRecaller(recallKV)
	case "request":
		return recall.NewReqRecall(), nil
	case "emb":
		client, err := r.GetZrecallService(opt.Service)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return recall.NewZRecallImpl(client, opt.RecallType, opt.StatsName, opt.RawSize), nil
	case "bidBoost":
		recallKV, err := r.GetRecallKV(opt.RecallKV)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return recall.NewBidBoostRecaller(recallKV, opt.CrowIDs)
	case "mock":
		return recall.NewMockRecaller(), nil
	}
	return nil, unknownDriverError(res.Driver)
}

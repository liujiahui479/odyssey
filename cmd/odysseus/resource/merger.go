package resource

import (
	"os"

	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/merger"
)

func (r *Resource) GetMerger(name string) (common.Merger, error) {
	merger, ok := r.Merger[name]
	if ok {
		return merger, nil
	}
	opt, ok := lo.Find(r.options.Merger, func(opt options.Resource[options.Merger]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	merger, err = r.NewMerger(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Merger[name] = merger
	return merger, nil
}

func (r *Resource) NewMerger(res options.Resource[options.Merger]) (common.Merger, error) {
	opt := res.Options
	switch res.Driver {
	case "all":
		unitName := os.Getenv("ZHIHU_UNIT_NAME")
		if unitName == "odysseus-index-mig" {
			cpDB, err := r.GetCPKV(opt.CpKV)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}

			lbCreativeKV, err := r.GetLBCreativeKV(opt.LBCreativeKV)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			return merger.NewAllv2Merger(cpDB, lbCreativeKV), nil
		} else {
			creativeKV, err := r.GetCreativeKV(opt.CreativeKV)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			promotionKV, err := r.GetPromotionKV(opt.PromotionKV)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			contentKV, err := r.GetContentKV(opt.ContentKV)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			lbCreativeKV, err := r.GetLBCreativeKV(opt.LBCreativeKV)
			if err != nil {
				return nil, createResourceError(res.Name, err)
			}
			return merger.NewAllMerger(creativeKV, promotionKV, contentKV, lbCreativeKV), nil
		}

	case "fixed":
		return merger.NewFixedMerger(), nil
	}
	return nil, unknownDriverError(res.Driver)
}

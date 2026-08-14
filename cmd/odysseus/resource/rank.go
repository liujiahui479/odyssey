package resource

import (
	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/rank"
)

func (r *Resource) GetRank(name string) (common.Rank, error) {
	rank, ok := r.Rank[name]
	if ok {
		return rank, nil
	}
	opt, ok := lo.Find(r.options.Rank, func(opt options.Resource[options.Rank]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	rank, err = r.NewRank(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Rank[name] = rank
	return rank, nil
}

func (r *Resource) NewRank(res options.Resource[options.Rank]) (common.Rank, error) {
	opt := res.Options
	switch res.Driver {
	case "roughly":
		return rank.NewRoughlyRanker(opt.Max, opt.WhitelistMax, opt.WhitelistExtra), nil
	case "ocpcrank":
		return rank.NewOCPCRanker(), nil
	case "simple":
		return rank.NewSimpleRanker(opt.CtrUpperBounder, opt.CtrLowerBounder), nil
	case "search":
		return rank.NewSearchRank(), nil
	case "random":
		return rank.NewRandomTruncatePrerank(opt.Max), nil
	}
	return nil, unknownDriverError(res.Driver)
}

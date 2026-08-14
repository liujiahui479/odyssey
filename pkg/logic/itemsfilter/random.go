package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/filter"
)

type random struct {
	filter filter.Filter[*macro.Item]
}

func NewRand(rate float64) *random {
	return &random{
		filter: filter.NewRandom[*macro.Item](rate),
	}
}

func (f *random) Prepare() error { return nil }
func (f *random) Destroy() error { return nil }

func (f *random) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return f.filter.Filter(env.Ctx(), items), nil
}

func (f *random) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

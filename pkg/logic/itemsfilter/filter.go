package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type FilterFunc func(
	ctx *macro.Context,
	user *macro.User,
	ci *model.CreativeInfo,
	pi *model.PromotionInfo) bool

type allFilter struct {
	n string
	f FilterFunc
}

func NewAllFilter(name string, ff FilterFunc) *allFilter {
	return &allFilter{
		n: name,
		f: ff,
	}
}

func (a *allFilter) Prepare() error { return nil }
func (a *allFilter) Destroy() error { return nil }

func (a *allFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return a.filter(ctx, user, items, a.f), nil
}

func (a *allFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

func (a *allFilter) filter(
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
	predicate FilterFunc,
) macro.ItemList {
	result := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		val := model.GetCP(item)
		if predicate(ctx, user, val.CI, val.PI) {
			result = append(result, item)
		}
	}
	return result
}

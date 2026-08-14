package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type bidBoostFilter struct{}

func NewBidBoostFilter() *bidBoostFilter {
	return &bidBoostFilter{}
}

func (b *bidBoostFilter) Prepare() error { return nil }
func (b *bidBoostFilter) Destroy() error { return nil }

func (b *bidBoostFilter) Process(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		if item.BootFactor() <= 9.0 {
			res = append(res, item)
		} else {
			i, _ := model.GetItemContext(item)
			creativeDeep, creativeDeepUser := i.CreativeDeep, i.CreativeDeepUser

			if creativeDeep > 0.0 && creativeDeepUser > 0.0 {
				res = append(res, item)
			}
		}
	}
	return res, nil
}

func (b *bidBoostFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

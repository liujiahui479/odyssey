package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativeOpenPluginFilter struct{}

func NewCreativeOpenPluginFilter() *creativeOpenPluginFilter {
	return &creativeOpenPluginFilter{}
}

func (b *creativeOpenPluginFilter) Prepare() error { return nil }
func (b *creativeOpenPluginFilter) Destroy() error { return nil }

func (b *creativeOpenPluginFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		itx, _ := model.GetItemContext(item)
		if itx.OpenPlugin && len(itx.CreativeMeta.PluginIDs) == 0 {
			continue
		}
		res = append(res, item)
	}
	return res, nil
}

func (b *creativeOpenPluginFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

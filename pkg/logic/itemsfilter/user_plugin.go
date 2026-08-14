package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type userPluginFilter struct{}

func NewUserPluginFilter() *userPluginFilter {
	return &userPluginFilter{}
}

func (b *userPluginFilter) Prepare() error { return nil }
func (b *userPluginFilter) Destroy() error { return nil }

func (b *userPluginFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	if user.MemberID() == 0 {
		return items, nil
	}
	res := make(macro.ItemList, 0, len(items))
	u, ok := model.GetUser(user)
	clickPlugin, convPlugin := map[string]struct{}{}, map[string]struct{}{}
	if ok && u.ClickPlugin != nil {
		clickPlugin = u.ClickPlugin
	}
	if ok && u.ConvPlugin != nil {
		convPlugin = u.ConvPlugin
	}
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			res = append(res, item)
		} else {
			if itx, ok := model.GetItemContext(item); !ok || len(itx.CreativeMeta.PluginIDs) == 0 {
				res = append(res, item)
			} else {
				pluginIDs, clickPluginIDs := make([]string, 0), make([]string, 0)
				for _, pluginID := range itx.CreativeMeta.PluginIDs {
					if _, ok := convPlugin[pluginID]; ok {
						continue
					}
					pluginIDs = append(pluginIDs, pluginID)
					if _, ok := clickPlugin[pluginID]; ok {
						clickPluginIDs = append(clickPluginIDs, pluginID)
					}
				}
				if len(clickPluginIDs) > 0 {
					pluginIDs = clickPluginIDs
				}
				if len(pluginIDs) > 0 {
					itx.CreativeMeta.PluginIDs = pluginIDs
					res = append(res, item)
				}
			}
		}
	}
	return res, nil
}

func (b *userPluginFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

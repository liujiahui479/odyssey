package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pluginChannelFilter struct {
	channelIDWhiteList map[int64]bool
}

func NewPluginChannelFilter() *pluginChannelFilter {
	return &pluginChannelFilter{
		channelIDWhiteList: map[int64]bool{
			1303: true,
			1309: true,
			1342: true,
		},
	}
}

func (b *pluginChannelFilter) Prepare() error { return nil }
func (b *pluginChannelFilter) Destroy() error { return nil }

func (b *pluginChannelFilter) Process(_ *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) (macro.ItemList, error) {
	if user.MemberID() == 0 {
		return items, nil
	}
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return items, nil
	}
	res := make(macro.ItemList, 0, len(items))
	channelID := zlCtx.Channel.ID
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			res = append(res, item)
		} else if b.channelIDWhiteList[channelID] {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *pluginChannelFilter) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	return items, nil
}

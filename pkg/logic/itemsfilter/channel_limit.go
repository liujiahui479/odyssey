package itemsfilter

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/advertiserchannellimitdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ChannelLimitFilter struct {
	db *advertiserchannellimitdb.DB
}

func NewChannelLimitFilter(db *advertiserchannellimitdb.DB) *ChannelLimitFilter {
	return &ChannelLimitFilter{db: db}
}

func (f *ChannelLimitFilter) Prepare() error { return nil }
func (f *ChannelLimitFilter) Destroy() error { return nil }

func (f *ChannelLimitFilter) Process(
	_ *macro.Env,
	ctx *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return items, errors.New("invalid context")
	}

	channel := zlCtx.Channel
	result := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		val := model.GetCP(item)
		channelConf, exist := f.db.Get(val.PI.AdvertiserID)
		if !exist {
			result = append(result, item)
		}

		if _, cok := channelConf[channel.ID]; cok {
			result = append(result, item)
		}

	}
	return result, nil
}

func (f *ChannelLimitFilter) Fallback(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

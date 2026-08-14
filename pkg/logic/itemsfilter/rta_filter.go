package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/rtadb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type rtaAdvertiserFilter struct {
	cache *rtadb.RtaConfigCache
}

func NewRtaAdvertiserFilter(cache *rtadb.RtaConfigCache) *rtaAdvertiserFilter {
	return &rtaAdvertiserFilter{cache: cache}
}

func (f *rtaAdvertiserFilter) Prepare() error { return nil }
func (f *rtaAdvertiserFilter) Destroy() error { return nil }

func (f *rtaAdvertiserFilter) Process(
	_ *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	result := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		val := model.GetCP(item)
		if !f.cache.IsRtaAdvertiser(val.PI.AdvertiserID) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (f *rtaAdvertiserFilter) Fallback(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

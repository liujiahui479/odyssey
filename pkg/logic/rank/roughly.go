package rank

import (
	"math/rand"
	"slices"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/filter"
)

type roughlyRanker struct {
	whitelistFilter filter.Filter[*macro.Item]
	othersFilter    filter.Filter[*macro.Item]
	totalFilter     filter.Filter[*macro.Item]
}

func NewRoughlyRanker(max, whitelistMax int, extraWhitelist bool) *roughlyRanker {

	whitelistFilter := filter.NewTruncate[*macro.Item](nil)

	if whitelistMax > 0 {
		whitelistFilter = filter.NewTruncate[*macro.Item](filter.Fixed(whitelistMax))
	}

	othersFilter := filter.NewTruncate[*macro.Item](filter.Fixed(max))

	totalFilter := othersFilter

	if extraWhitelist {
		totalFilter = filter.NewTruncate[*macro.Item](filter.Fixed(max + whitelistMax))
	}
	return &roughlyRanker{
		whitelistFilter: whitelistFilter,
		othersFilter:    othersFilter,
		totalFilter:     totalFilter,
	}
}

func (r *roughlyRanker) Prepare() error { return nil }
func (r *roughlyRanker) Destroy() error { return nil }

func (r *roughlyRanker) Process(
	env *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	rawSize := len(items)

	rand.Shuffle(rawSize, func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
	whitelistItems := make([]*macro.Item, 0)
	othersItems := make([]*macro.Item, 0, rawSize)
	for _, item := range items {
		if slices.Contains(item.RecallType(), macro.RecallType_WhiteList) {
			whitelistItems = append(whitelistItems, item)
		} else {
			othersItems = append(othersItems, item)
		}
	}
	filteredWhitelistItems := r.whitelistFilter.Filter(env.Ctx(), whitelistItems)
	filteredOthersItems := r.othersFilter.Filter(env.Ctx(), othersItems)
	return r.totalFilter.Filter(env.Ctx(), append(filteredWhitelistItems, filteredOthersItems...)), nil
}

func (r *roughlyRanker) Fallback(
	_ *macro.Env, _ *macro.Context,
	_ *macro.User, items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

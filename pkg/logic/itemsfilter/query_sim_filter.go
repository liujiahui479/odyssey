package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

const (
	defaultCosSimThreshold float64 = 0.2
	defaultRecallThreshold float64 = 0.4
)

type querySimFilter struct {
	cosSimThreshold float64
	recallThreshold float64
	union           bool
}

func NewQuerySimFilter(cosSimThreshold, recallThreshold float64, union bool) *querySimFilter {
	if cosSimThreshold > 0.0 && recallThreshold > 0.0 {
		return &querySimFilter{
			cosSimThreshold: cosSimThreshold,
			recallThreshold: recallThreshold,
			union:           union,
		}
	}
	return &querySimFilter{
		cosSimThreshold: defaultCosSimThreshold,
		recallThreshold: defaultRecallThreshold,
		union:           true,
	}
}

func (b *querySimFilter) Prepare() error { return nil }
func (b *querySimFilter) Destroy() error { return nil }

func (b *querySimFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	var valid bool
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		i, _ := model.GetItemContext(item)
		if b.union {
			valid = i.CosSim >= b.cosSimThreshold || i.QueryRecall >= b.recallThreshold
		} else {
			valid = i.CosSim >= b.cosSimThreshold && i.QueryRecall >= b.recallThreshold
		}
		if valid {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *querySimFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

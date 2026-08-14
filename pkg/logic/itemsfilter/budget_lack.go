package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type budgetLack struct{}

func NewBudgetLack() (*budgetLack, error) {
	return &budgetLack{}, nil
}

func (b *budgetLack) Prepare() error { return nil }
func (b *budgetLack) Destroy() error { return nil }

func (b *budgetLack) Process(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		it, _ := model.GetItemContext(item)
		if isOK(it.PreciseServingLevel, it.Cost) {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *budgetLack) Fallback(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

func isOK(level int8, cost float64) bool {
	if level == 0 {
		return true
	}

	switch level {
	case 1:
		return cost < 1500
	case 2:
		return cost < 300
	case 3:
		return cost < 150
	}

	return false
}

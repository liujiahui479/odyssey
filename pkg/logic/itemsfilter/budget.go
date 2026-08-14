package itemsfilter

import (
	"math/rand"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	rand2 "git.in.zhihu.com/commercial/zplus-odyssey/pkg/rand"
)

type budget struct {
	r    *rand.Rand
	ir   map[int8]int
	or   map[int8]int
	lbor map[int8]int
}

func NewBudget(insideRate, outsideRate, lbOutsideRate map[int8]int) *budget {
	return &budget{
		r:    rand.New(rand2.NewLockSource()),
		ir:   insideRate,
		or:   outsideRate,
		lbor: lbOutsideRate,
	}
}

func (b *budget) Prepare() error { return nil }
func (b *budget) Destroy() error { return nil }

func (b *budget) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	r := b.r.Intn(RandNum)
	g := b.groupBy(ctx, items)
	res := make(macro.ItemList, 0, len(items))
	for typ, vals := range g {
		var t []*macro.Item
		switch typ {
		case Outside:
			t = lo.Filter(vals, func(item *macro.Item, index int) bool {
				itemZl, _ := model.GetItemContext(item)
				return b.isLimit(b.ir, itemZl.ZocaServingLevel, r)
			})
		case InZPlus, InOther:
			t = lo.Filter(vals, func(item *macro.Item, index int) bool {
				itemZl, _ := model.GetItemContext(item)
				return b.isLimit(b.or, itemZl.ZocaServingLevel, r)
			})
		case InLowBudget:
			t = lo.Filter(vals, func(item *macro.Item, index int) bool {
				itemZl, _ := model.GetItemContext(item)
				return b.isLimit(b.lbor, itemZl.PreciseServingLevel, r)
			})
		}
		res = append(res, t...)
	}

	return res, nil
}

func (b *budget) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

func (b *budget) groupBy(ctx *macro.Context, items macro.ItemList) map[int8][]*macro.Item {
	ctxZl, _ := model.GetContext(ctx)
	t := lo.GroupBy(items, func(item *macro.Item) int8 {
		val := model.GetCP(item)
		switch {
		case val.PI.TrafficSource == model.TrafficSourceOutside:
			return Outside
		case model.IsInsideBudget(ctxZl.Channel.BudgetLevel):
			return InZPlus
		case model.IsLowBudgetChannel(ctxZl.Channel.LowBudget) &&
			val.PI.ServingLevel < model.XgFqQuit &&
			val.PI.ZocaServingLevel == model.XgZocaFqQuit:
			return InLowBudget
		default:
			return InOther
		}
	})
	return t
}

func (b *budget) isLimit(rate map[int8]int, level int8, r int) bool {
	val, ok := rate[level]
	if !ok {
		return false
	}
	return r < val
}

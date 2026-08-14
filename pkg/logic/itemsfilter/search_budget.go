package itemsfilter

import (
	"math/rand"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	rand2 "git.in.zhihu.com/commercial/zplus-odyssey/pkg/rand"
)

type searchBudget struct {
	r  *rand.Rand
	ir map[int8]int
}

func NewSearchBudget(insideRate map[int8]int) *searchBudget {
	return &searchBudget{
		r:  rand.New(rand2.NewLockSource()),
		ir: insideRate,
	}
}

func (b *searchBudget) Prepare() error { return nil }
func (b *searchBudget) Destroy() error { return nil }

func (b *searchBudget) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

func (b *searchBudget) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	r := b.r.Intn(RandNum)
	res := lo.Filter(items, func(item *macro.Item, index int) bool {
		itemZl, _ := model.GetItemContext(item)
		return b.isLimit(b.ir, itemZl.CP.PI.ServingLevel, r)
	})
	return res, nil
}

func (b *searchBudget) isLimit(rate map[int8]int, level int8, r int) bool {
	val, ok := rate[level]
	if !ok {
		return false
	}

	return r < val
}

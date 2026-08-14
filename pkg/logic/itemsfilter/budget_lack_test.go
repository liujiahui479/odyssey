package itemsfilter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type BudgetLackFilterTestSuite struct {
	suite.Suite
	u *budgetLack
}

func TestBudgetLackFilterTestSuite(t *testing.T) {
	suite.Run(t, new(BudgetLackFilterTestSuite))
}

func (t *BudgetLackFilterTestSuite) SetupTest() {
	t.u, _ = NewBudgetLack()
}

func (t *BudgetLackFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().
		WithCreativeID(1).
		Build()
	model.SetItemContext(item1, &model.ItemContext{
		PreciseServingLevel: 1,
		Cost:                1600,
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().
		WithCreativeID(2).
		Build()
	model.SetItemContext(item2, &model.ItemContext{
		PreciseServingLevel: 2,
		Cost:                301,
	})
	items = append(items, item2)

	item3 := macro.ItemBuilder().
		WithCreativeID(3).
		Build()
	model.SetItemContext(item3, &model.ItemContext{
		PreciseServingLevel: 3,
		Cost:                140,
	})
	items = append(items, item3)

	item4 := macro.ItemBuilder().
		WithCreativeID(11).
		Build()
	model.SetItemContext(item4, &model.ItemContext{
		PreciseServingLevel: 0,
		Cost:                2000,
	})
	items = append(items, item4)

	item5 := macro.ItemBuilder().
		WithCreativeID(4).
		Build()
	model.SetItemContext(item5, &model.ItemContext{
		PreciseServingLevel: 3,
		Cost:                2000,
	})
	items = append(items, item5)

	res, _ := t.u.Process(nil, nil, nil, items)
	assert.Len(t.T(), res, 2)
	assert.Contains(t.T(), []int64{res[0].CreativeID(), res[1].CreativeID()}, int64(3))
	assert.Contains(t.T(), []int64{res[0].CreativeID(), res[1].CreativeID()}, int64(11))
}

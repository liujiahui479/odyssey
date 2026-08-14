package itemsfilter

import (
	"math/rand"
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type mockRand struct{}

func NewMockRand() *mockRand {
	return &mockRand{}
}

func (m *mockRand) Int63() int64 {
	return 1 << 37
}

func (m *mockRand) Seed(seed int64) {
}

type BudgetFilterTestSuite struct {
	suite.Suite
	b *budget
}

func TestBudgetFilterTestSuite(t *testing.T) {
	suite.Run(t, new(BudgetFilterTestSuite))
}

func (t *BudgetFilterTestSuite) SetupTest() {
	insideRate := map[int8]int{
		0: 100,
		1: 80,
		2: 10,
		3: 10,
		4: 0,
	}
	outsideRate := map[int8]int{
		0: 100,
		1: 80,
		2: 50,
		3: 30,
		4: 0,
	}
	lbOutsideRate := map[int8]int{
		0: 0,
		1: 10,
		2: 5,
		3: 1,
		4: 0,
	}
	t.b = NewBudget(insideRate, outsideRate, lbOutsideRate)
	t.b.r = rand.New(NewMockRand())
}

func (t *BudgetFilterTestSuite) TestProcess() {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "0",
		},
	})
	var items macro.ItemList
	item1 := macro.ItemBuilder().WithCreativeID(1).Build()
	item1.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 1,
		},
		PI: &model.PromotionInfo{
			TrafficSource: model.TrafficSourceOutside,
		},
	})
	model.SetItemContext(item1, &model.ItemContext{
		ZocaServingLevel:    1,
		PreciseServingLevel: 0,
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithCreativeID(2).Build()
	item2.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 2,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqHalf,
			ZocaServingLevel: model.XgFqLimit,
		},
	})
	model.SetItemContext(item2, &model.ItemContext{
		ZocaServingLevel:    3,
		PreciseServingLevel: 0,
	})
	items = append(items, item2)

	item3 := macro.ItemBuilder().WithCreativeID(3).Build()
	item3.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 3,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqLimit,
			ZocaServingLevel: model.XgZocaFqQuit,
		},
	})
	model.SetItemContext(item3, &model.ItemContext{
		ZocaServingLevel:    4,
		PreciseServingLevel: 1,
	})
	items = append(items, item3)

	item4 := macro.ItemBuilder().WithCreativeID(4).Build()
	item4.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 4,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqQuit,
			ZocaServingLevel: model.XgZocaFqQuit,
		},
	})
	model.SetItemContext(item4, &model.ItemContext{
		ZocaServingLevel:    4,
		PreciseServingLevel: 0,
	})
	items = append(items, item4)

	item5 := macro.ItemBuilder().WithCreativeID(5).Build()
	item5.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 5,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqLimit,
			ZocaServingLevel: model.XgZocaFqQuit,
		},
	})
	model.SetItemContext(item5, &model.ItemContext{
		ZocaServingLevel:    4,
		PreciseServingLevel: 1,
	})
	items = append(items, item5)

	res, _ := t.b.Process(nil, ctx, nil, items)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), 1, int(res[0].Cps().(*model.CP).CI.CreativeID))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "1",
		},
	})
	res, _ = t.b.Process(nil, ctx, nil, items)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), res[0].Cps().(*model.CP).CI.CreativeID, int64(1))
}

func (t *BudgetFilterTestSuite) TestGroupBy() {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "0",
		},
	})

	var items macro.ItemList
	item1 := macro.ItemBuilder().Build()
	item1.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 1,
		},
		PI: &model.PromotionInfo{
			TrafficSource: model.TrafficSourceOutside,
		},
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().Build()
	item2.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 2,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqHalf,
			ZocaServingLevel: model.XgFqLimit,
		},
	})
	items = append(items, item2)

	item3 := macro.ItemBuilder().Build()
	item3.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 3,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqLimit,
			ZocaServingLevel: model.XgZocaFqQuit,
		},
	})
	items = append(items, item3)

	item4 := macro.ItemBuilder().Build()
	item4.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 4,
		},
		PI: &model.PromotionInfo{
			ServingLevel:     model.XgFqQuit,
			ZocaServingLevel: model.XgZocaFqQuit,
		},
	})
	items = append(items, item4)

	res := t.b.groupBy(ctx, items)
	assert.Equal(t.T(), 2, len(res))
	assert.Equal(t.T(), 1, len(res[Outside]))
	assert.Equal(t.T(), 3, len(res[InOther]))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 9999,
			LowBudget:   "1",
		},
	})
	res = t.b.groupBy(ctx, items)
	assert.Equal(t.T(), 2, len(res))
	assert.Equal(t.T(), 1, len(res[Outside]))
	assert.Equal(t.T(), 3, len(res[InZPlus]))

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "1",
		},
	})
	res = t.b.groupBy(ctx, items)
	assert.Equal(t.T(), 3, len(res))
	assert.Equal(t.T(), 1, len(res[Outside]))
	assert.Equal(t.T(), 1, len(res[InLowBudget]))
	assert.Equal(t.T(), 2, len(res[InOther]))
}

func (t *BudgetFilterTestSuite) TestIsLimit() {
	rate := map[int8]int{0: 100, 1: 80, 2: 10, 3: 10, 4: 0}
	assert.True(t.T(), t.b.isLimit(rate, 2, 9))
	assert.False(t.T(), t.b.isLimit(rate, 2, 10))
	assert.False(t.T(), t.b.isLimit(rate, 5, 9))
}

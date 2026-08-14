package itemsfilter

import (
	"math/rand"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type SearchBudgetFilterTestSuite struct {
	suite.Suite
	b *searchBudget
}

func (t *SearchBudgetFilterTestSuite) SetupTest() {
	insideRate := map[int8]int{
		0: 100,
		1: 80,
		2: 10,
		3: 10,
		4: 0,
	}
	t.b = NewSearchBudget(insideRate)
	t.b.r = rand.New(NewMockRand())
}

func (t *SearchBudgetFilterTestSuite) TestProcess() {
	ctx := macro.ContextBuilder().Build()
	var items macro.ItemList
	item1 := macro.ItemBuilder().Build()
	item1.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 1,
		},
		PI: &model.PromotionInfo{
			ServingLevel: model.XgFqAll,
		},
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().Build()
	item2.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 2,
		},
		PI: &model.PromotionInfo{
			ServingLevel: model.XgFqMost,
		},
	})
	items = append(items, item2)

	item3 := macro.ItemBuilder().Build()
	item3.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 3,
		},
		PI: &model.PromotionInfo{
			ServingLevel: model.XgFqHalf,
		},
	})
	items = append(items, item3)

	item4 := macro.ItemBuilder().Build()
	item4.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 4,
		},
		PI: &model.PromotionInfo{
			ServingLevel: model.XgFqLimit,
		},
	})
	items = append(items, item4)

	item5 := macro.ItemBuilder().Build()
	item5.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 5,
		},
		PI: &model.PromotionInfo{
			ServingLevel: model.XgFqQuit,
		},
	})
	items = append(items, item5)

	res, _ := t.b.Process(nil, ctx, nil, items)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), 1, int(res[0].Cps().(*model.CP).CI.CreativeID))
}

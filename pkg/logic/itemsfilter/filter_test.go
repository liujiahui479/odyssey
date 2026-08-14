package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type AllFilterTestSuite struct {
	suite.Suite
	a *allFilter
}

func TestAllFilterTestSuite(t *testing.T) {
	suite.Run(t, new(AllFilterTestSuite))
}

func (t *AllFilterTestSuite) SetupTest() {
	t.a = NewAllFilter("os", OSFilter)
}

func (t *AllFilterTestSuite) TestProcess() {
	ctx := macro.ContextBuilder().Build()
	user := macro.UserBuilder().Build()

	var items macro.ItemList
	item1 := macro.ItemBuilder().Build()
	item1.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 1,
		},
		PI: &model.PromotionInfo{
			Targeting: model.Targeting{
				OSMap: map[int64]struct{}{},
			},
		},
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().Build()
	item2.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 2,
		},
		PI: &model.PromotionInfo{
			Targeting: model.Targeting{
				OSMap: map[int64]struct{}{1: {}},
			},
		},
	})
	items = append(items, item2)

	res, _ := t.a.Process(nil, ctx, user, items)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), 1, int(res[0].Cps().(*model.CP).CI.CreativeID))

	user.SetOS(1)
	res, _ = t.a.Process(nil, ctx, user, items)
	assert.Len(t.T(), res, 2)
	assert.Equal(t.T(), 1, int(res[0].Cps().(*model.CP).CI.CreativeID))
	assert.Equal(t.T(), 2, int(res[1].Cps().(*model.CP).CI.CreativeID))
}

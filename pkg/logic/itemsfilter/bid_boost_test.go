package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type BidBoostFilterTestSuite struct {
	suite.Suite
	u *bidBoostFilter
}

func TestBidBoostFilterTestSuite(t *testing.T) {
	suite.Run(t, new(BidBoostFilterTestSuite))
}

func (t *BidBoostFilterTestSuite) SetupTest() {
	t.u = NewBidBoostFilter()
}

func (t *BidBoostFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().WithCreativeID(1).WithBootFactor(2.0).Build()
	model.SetItemContext(item1, &model.ItemContext{
		CreativeDeep:     0.3,
		CreativeDeepUser: 0.5,
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithCreativeID(2).WithBootFactor(12.0).Build()
	model.SetItemContext(item2, &model.ItemContext{
		CreativeDeep:     0.3,
		CreativeDeepUser: 0.5,
	})
	items = append(items, item2)

	item3 := macro.ItemBuilder().WithCreativeID(3).WithBootFactor(12.0).Build()
	model.SetItemContext(item3, &model.ItemContext{
		CreativeDeep:     0.0,
		CreativeDeepUser: 0.5,
	})
	items = append(items, item3)

	item4 := macro.ItemBuilder().WithCreativeID(4).WithBootFactor(12.0).Build()
	model.SetItemContext(item4, &model.ItemContext{
		CreativeDeep:     0.1,
		CreativeDeepUser: 0.0,
	})
	items = append(items, item4)

	res, _ := t.u.Process(nil, nil, nil, items)
	assert.Len(t.T(), res, 2)
	assert.Equal(t.T(), res[0].CreativeID(), int64(1))
	assert.Equal(t.T(), res[1].CreativeID(), int64(2))
}

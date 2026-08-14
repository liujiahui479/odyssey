package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UniqFilterTestSuite struct {
	suite.Suite
	u *uniq
}

func TestUniqFilterTestSuite(t *testing.T) {
	suite.Run(t, new(UniqFilterTestSuite))
}

func (t *UniqFilterTestSuite) SetupTest() {
	t.u, _ = NewUniq()
}

func (t *UniqFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().
		WithContentUnit(&macro.ContentUnit{
			ContentID:   1,
			ContentType: macro.ContentType_ANSWER,
		}).
		WithBid(5).
		WithCreativeID(1).
		Build()
	items = append(items, item1)

	item2 := macro.ItemBuilder().
		WithContentUnit(&macro.ContentUnit{
			ContentID:   1,
			ContentType: macro.ContentType_ANSWER,
		}).
		WithBid(4).
		WithCreativeID(2).
		Build()
	items = append(items, item2)

	item3 := macro.ItemBuilder().
		WithContentUnit(&macro.ContentUnit{
			ContentID:   2,
			ContentType: macro.ContentType_ANSWER,
		}).
		WithBid(4).
		WithCreativeID(3).
		Build()
	items = append(items, item3)

	res, _ := t.u.Process(nil, nil, nil, items)
	assert.Len(t.T(), res, 2)
	assert.Contains(t.T(), []int64{res[0].CreativeID(), res[1].CreativeID()}, int64(1))
	assert.Contains(t.T(), []int64{res[0].CreativeID(), res[1].CreativeID()}, int64(3))
}

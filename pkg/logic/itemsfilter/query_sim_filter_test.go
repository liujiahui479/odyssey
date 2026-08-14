package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func Test_querySimFilter_Process(t *testing.T) {
	filter := NewQuerySimFilter(0.2, 0.5, true)
	items := make(macro.ItemList, 0)
	item0 := macro.ItemBuilder().Build()
	model.SetItemContext(item0, &model.ItemContext{
		BidPrice:    10,
		CosSim:      0.1,
		QueryRecall: 0.4,
	})
	items = append(items, item0)
	item1 := macro.ItemBuilder().Build()
	model.SetItemContext(item1, &model.ItemContext{
		BidPrice:    20,
		CosSim:      0.3,
		QueryRecall: 0.6,
	})
	items = append(items, item1)
	item2 := macro.ItemBuilder().Build()
	model.SetItemContext(item2, &model.ItemContext{
		BidPrice:    30,
		CosSim:      0.1,
		QueryRecall: 0.6,
	})
	items = append(items, item2)
	res, _ := filter.Process(nil, nil, nil, items)
	assert.Equal(t, 2, len(res))
	itx, _ := model.GetItemContext(res[0])
	assert.Equal(t, float64(20), itx.BidPrice)
}

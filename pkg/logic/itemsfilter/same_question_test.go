package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func buildItems() (macro.ItemList, macro.ItemList) {
	var items1, items2 macro.ItemList
	item0 := macro.ItemBuilder().Build()
	cp0 := &model.CP{
		CI: &model.CreativeInfo{
			ID:         "ct:1040610",
			QuestionID: 123,
		},
		PI: &model.PromotionInfo{
			BidPrice:      40,
			TrafficSource: 1,
			OcpxType:      0,
			OcpxGoal:      0,
			CostType:      0,
			AdBidPrice:    40,
		},
	}
	item0.SetCps(cp0)
	model.SetItemContext(item0, &model.ItemContext{
		BidPrice:          40,
		BidDiscountFactor: 1,
		OcpcBidPrice:      27,
		PredictCTR:        0.01940414309501648,
		Allowance:         0.059873943108924715,
		Lambda:            1.0,
	})

	item1 := macro.ItemBuilder().Build()
	cp1 := &model.CP{
		CI: &model.CreativeInfo{
			ID: "1016535",
		},
		PI: &model.PromotionInfo{
			BidPrice:      70,
			TrafficSource: 1,
			OcpxType:      1,
			OcpxGoal:      15,
			CostType:      5,
			AdBidPrice:    70,
		},
	}
	item1.SetCps(cp1)
	model.SetItemContext(item1, &model.ItemContext{
		BidPrice:          70,
		BidDiscountFactor: 1,
		OcpcBidPrice:      77,
		PredictCTR:        0.00027854871749878,
		Allowance:         0.22182226313301617,
		Lambda:            1.0,
	})

	item2 := macro.ItemBuilder().Build()
	cp2 := &model.CP{
		CI: &model.CreativeInfo{
			ID: "ct:1007759",
		},
		PI: &model.PromotionInfo{
			BidPrice:      65,
			TrafficSource: 1,
			OcpxType:      0,
			OcpxGoal:      0,
			CostType:      0,
			AdBidPrice:    65,
		},
	}
	item2.SetCps(cp2)
	model.SetItemContext(item2, &model.ItemContext{
		BidPrice:          65,
		BidDiscountFactor: 1,
		OcpcBidPrice:      431,
		PredictCTR:        0.63597389459609985,
		Allowance:         0.7897363180071051,
		Lambda:            1.0,
	})
	items1 = append(items1, item0, item1, item2)

	item3 := macro.ItemBuilder().Build()
	cp3 := &model.CP{
		CI: &model.CreativeInfo{
			ID:         "ct:1040611",
			QuestionID: 123,
		},
		PI: &model.PromotionInfo{
			BidPrice:      40,
			TrafficSource: 1,
			OcpxType:      0,
			OcpxGoal:      0,
			CostType:      0,
			AdBidPrice:    40,
		},
	}
	item3.SetCps(cp3)
	model.SetItemContext(item3, &model.ItemContext{
		BidPrice:          50,
		BidDiscountFactor: 1,
		OcpcBidPrice:      27,
		PredictCTR:        0.01940414309501648,
		Allowance:         0.059873943108924715,
		Lambda:            1.0,
	})
	items2 = append(items2, item0, item3)
	return items1, items2
}

func Test_sameQuestion_Process(t *testing.T) {
	filter := NewSameQuestionFilter()
	items1, items2 := buildItems()
	items1, _ = filter.Process(nil, nil, nil, items1)
	assert.Equal(t, len(items1), 3)

	items2, _ = filter.Process(nil, nil, nil, items2)
	assert.Equal(t, len(items2), 1)
	assert.Equal(t, model.GetCP(items2[0]).CI.ID, "ct:1040611")
}

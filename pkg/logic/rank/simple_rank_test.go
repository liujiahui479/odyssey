package rank

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func buildItems1() macro.ItemList {
	var items macro.ItemList
	item0 := macro.ItemBuilder().Build()
	cp0 := &model.CP{
		CI: &model.CreativeInfo{
			ID: "ct:1040610",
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
		BidDiscountFactor: 1,
		OcpcBidPrice:      431,
		PredictCTR:        0.63597389459609985,
		Allowance:         0.7897363180071051,
		Lambda:            1.0,
	})
	items = append(items, item0, item1, item2)
	return items
}

func Test_simpleRanker_Process(t *testing.T) {
	ranker := NewSimpleRanker(0.5, 0.005)
	ctx := setContext()
	items := buildItems1()
	items, _ = ranker.Process(nil, ctx, nil, items)
	assert.Equal(t, len(items), 3)

	item0, _ := model.GetItemContext(items[0])
	assert.Equal(t, item0.ECPM, 32.5)

	item1, _ := model.GetItemContext(items[1])
	assert.Equal(t, item1.ECPM, 0.7761657238006592)

	item2, _ := model.GetItemContext(items[2])
	assert.Equal(t, item2.ECPM, 0.35000000000000003)
}

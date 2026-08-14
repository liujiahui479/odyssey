package rank

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func buildItems() macro.ItemList {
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
		BidPrice:   55,
		PredictCTR: 0.01940414309501648,
		Allowance:  0.059873943108924715,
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
		BidPrice:   77,
		PredictCTR: 0.025827854871749878,
		Allowance:  0.22182226313301617,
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
		BidPrice:   431,
		PredictCTR: 0.023597389459609985,
		Allowance:  0.7897363180071051,
	})

	item3 := macro.ItemBuilder().Build()
	cp3 := &model.CP{
		CI: &model.CreativeInfo{
			ID: "ct:1007059",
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
	item3.SetCps(cp3)
	model.SetItemContext(item3, &model.ItemContext{
		BidPrice:   431,
		PredictCTR: 0.0,
		Allowance:  0.7897363180071051,
	})
	items = append(items, item0, item1, item2, item3)
	return items
}

func setContext() *macro.Context {
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			BudgetLevel: 4,
			LowBudget:   "1",
		},
		Request: &odypb.GetPromotionContentsRequest{
			Transmission: &odypb.Transmission{
				IsCost: 1,
			},
		},
	})
	return ctx
}

func Test_ocpcRanker_Process(t *testing.T) {
	ctx := setContext()
	items := buildItems()
	or := &ocpcRanker{}
	items, _ = or.Process(nil, ctx, nil, items)
	assert.Equal(t, len(items), 3)

	item0, _ := model.GetItemContext(items[0])
	assert.Equal(t, item0.ECPM, 10.960211175099008)

	item1, _ := model.GetItemContext(items[1])
	assert.Equal(t, item1.ECPM, 2.210567088257757)

	item2, _ := model.GetItemContext(items[2])
	assert.Equal(t, item2.ECPM, 1.1271018133348312)
}

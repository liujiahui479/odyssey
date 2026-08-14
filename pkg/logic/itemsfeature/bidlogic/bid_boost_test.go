package bidlogic

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func buildBidBoostItems() macro.ItemList {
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
		BidBoostFactor: 1.0,
		BidPrice:       200,
		ECPM:           0.1940414309501648,
		Allowance:      0.059873943108924715,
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
		CreativeDeepUser: 0.65,
		BidBoostFactor:   2.0,
		BidPrice:         30,
		ECPM:             0.85827854871749878,
		Allowance:        0.22182226313301617,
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
		BidPrice:         50,
		ECPM:             1.23597389459609985,
		Allowance:        0.7897363180071051,
		CreativeDeepUser: 0.65,
		CreativeDeep:     0.8,
	})

	item3 := macro.ItemBuilder().Build()
	item3.SetBootFactor(1.0)
	cp3 := &model.CP{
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
	item3.SetCps(cp3)
	model.SetItemContext(item3, &model.ItemContext{
		BidPrice:         50,
		ECPM:             1.23597389459609985,
		Allowance:        0.7897363180071051,
		BidBoostFactor:   6.0,
		CreativeDeepUser: 0.85,
		CreativeDeep:     0.8,
	})

	items = append(items, item0, item1, item2, item3)
	return items
}

func Test_bidBoost_Process(t *testing.T) {
	items := buildBidBoostItems()
	or := &bidBoost{
		pctrExpo:      5.0,
		pcvrExpo:      5.0,
		pDeepUserExpo: 5.0,
		pDeepExpo:     5.0,
		lambdaFloor:   3.0,
		lambdaCeil:    12.0,
	}
	_ = or.Process(nil, nil, nil, items)
	assert.Equal(t, len(items), 4)

	item0, _ := model.GetItemContext(items[0])
	assert.Equal(t, item0.BidPrice, 200.0)
	assert.Equal(t, item0.ECPM, 0.1940414309501648)

	item1, _ := model.GetItemContext(items[1])
	assert.Equal(t, item1.BidPrice, 60.0)
	assert.Equal(t, item1.ECPM, 1.4947348343019815)

	item2, _ := model.GetItemContext(items[2])
	assert.Equal(t, item2.BidPrice, 50.0)
	assert.Equal(t, item2.ECPM, 1.23597389459609985)

	item3, _ := model.GetItemContext(items[3])
	assert.Equal(t, item3.BidPrice, 494.69212760873893)
	assert.Equal(t, item3.ECPM, 5.204740641642653)
}

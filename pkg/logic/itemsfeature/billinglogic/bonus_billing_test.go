package billinglogic

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func buildItems() macro.ItemList {
	var items macro.ItemList
	item0 := macro.ItemBuilder().Build()
	model.SetItemContext(item0, &model.ItemContext{
		BidPrice:   84,
		ECPM:       4.349443567616859,
		Allowance:  0.517131222112098,
		PredictCTR: 0.04562276601791382,
		CP: &model.CP{PI: &model.PromotionInfo{
			CostType: 5,
		}},
	})

	item2 := macro.ItemBuilder().Build()
	model.SetItemContext(item2, &model.ItemContext{
		BidPrice:   49,
		ECPM:       2.820669121391541,
		Allowance:  0.5505704351732792,
		PredictCTR: 0.04632854461669922,
		CP: &model.CP{PI: &model.PromotionInfo{
			CostType: 5,
		}},
	})

	item3 := macro.ItemBuilder().Build()
	model.SetItemContext(item3, &model.ItemContext{
		BidPrice:   47,
		ECPM:       2.7791630027671648,
		Allowance:  0.5487633941551043,
		PredictCTR: 0.0474553108215332,
		CP: &model.CP{PI: &model.PromotionInfo{
			CostType: 5,
		}},
	})

	item4 := macro.ItemBuilder().Build()
	model.SetItemContext(item4, &model.ItemContext{
		BidPrice:   39,
		ECPM:       2.537110752806813,
		Allowance:  0.5734998652793473,
		PredictCTR: 0.05034899711608887,
		CP: &model.CP{PI: &model.PromotionInfo{
			CostType: 5,
		}},
	})

	item5 := macro.ItemBuilder().Build()
	model.SetItemContext(item5, &model.ItemContext{
		BidPrice:   35,
		ECPM:       2.2719506652811137,
		Allowance:  0.6331521006086437,
		PredictCTR: 0.046822816133499146,
		CP: &model.CP{PI: &model.PromotionInfo{
			CostType: 0,
		}},
	})

	item6 := macro.ItemBuilder().Build()
	model.SetItemContext(item6, &model.ItemContext{
		BidPrice:   30,
		ECPM:       1.6954965809868878,
		Allowance:  0.3654338339852398,
		PredictCTR: 0.04433542490005493,
		CP: &model.CP{PI: &model.PromotionInfo{
			CostType: 5,
		}},
	})
	items = append(items, item0, item2, item3, item4, item5, item6)
	return items
}

func Test_bonusBulling_Process(t *testing.T) {
	bb := bonusBulling{}
	items := buildItems()
	_ = bb.Process(nil, nil, nil, items)
	item0, _ := model.GetItemContext(items[0])
	item1, _ := model.GetItemContext(items[1])
	item2, _ := model.GetItemContext(items[2])
	item3, _ := model.GetItemContext(items[3])
	item4, _ := model.GetItemContext(items[4])
	item5, _ := model.GetItemContext(items[5])
	assert.Equal(t, item0.Cost, float64(51.490974141615105))
	assert.Equal(t, item1.Cost, float64(49))
	assert.Equal(t, item2.Cost, float64(42.89936435416795))
	assert.Equal(t, item3.Cost, float64(34.733557712891))
	assert.Equal(t, item4.Cost, float64(35))
	assert.Equal(t, item5.Cost, float64(30))
}

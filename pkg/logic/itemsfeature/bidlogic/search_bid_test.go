package bidlogic

import (
	"context"
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type fakeKV struct {
	db.KV[int64, float64]
	kmap map[int64]float64
}

func NewFakeKV() *fakeKV {
	return &fakeKV{
		kmap: map[int64]float64{
			1234: 100.0,
		},
	}
}

func (f *fakeKV) Get(ctx context.Context, id int64) (float64, error) {
	return f.kmap[id], nil
}

func Test_searchBidProcess(t *testing.T) {
	kv := NewFakeKV()
	b := NewSearchBid(kv, 20, 35, true)
	items := make(macro.ItemList, 3)
	for i := 0; i < 3; i++ {
		items[i] = macro.ItemBuilder().Build()
		model.SetItemContext(items[i], &model.ItemContext{})
	}

	cp := &model.CP{
		PI: &model.PromotionInfo{
			CostType: model.CostTypeOCPX,
			BidPrice: 5,
		},
	}
	items[0].SetCps(cp)
	items[0].SetCreativeID(1234)

	items[1].SetCps(cp)

	cp = &model.CP{
		PI: &model.PromotionInfo{
			CostType: model.CostTypeCPC,
			BidPrice: 5,
		},
	}
	items[2].SetCps(cp)

	_ = b.Process(macro.EnvBuilder().Build(), nil, nil, items)

	c, _ := model.GetItemContext(items[0])
	assert.Equal(t, c.BidPrice, 100.0)

	c, _ = model.GetItemContext(items[1])
	assert.Equal(t, c.BidPrice, 35.0)

	c, _ = model.GetItemContext(items[2])
	assert.Equal(t, c.BidPrice, 20.0)
}

package bidlogic

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type searchBid struct {
	creativeAvgCPCKV      db.KV[int64, float64]
	searchCPCMinBidPrice  float64
	searchOCPXMinBidPrice float64
	useHistroy            bool
}

func NewSearchBid(kv db.KV[int64, float64], searchCPCMinBidPrice, searchOCPXMinBidPrice float64, useHistory bool) *searchBid {
	return &searchBid{
		creativeAvgCPCKV:      kv,
		searchCPCMinBidPrice:  searchCPCMinBidPrice,
		searchOCPXMinBidPrice: searchOCPXMinBidPrice,
		useHistroy:            useHistory,
	}
}

func (b *searchBid) Prepare() error { return nil }

func (b *searchBid) Destroy() error { return nil }

func (b *searchBid) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) error {
	for _, item := range items {
		cp := model.GetCP(item)
		itemCtx, ok := model.GetItemContext(item)
		if !ok || itemCtx == nil {
			continue
		}
		var bidPrice float64
		bidPrice = cp.PI.BidPrice

		if bidPrice <= 0 {
			continue
		}

		if b.useHistroy {
			var err error
			bidPrice, err = b.creativeAvgCPCKV.Get(env.Ctx(), item.CreativeID())
			if err != nil {
				log.Warnf(env.Ctx(), "get creative avg cpc failed: %v", err)
			}
		}
		switch cp.PI.CostType {
		case model.CostTypeCPC:
			bidPrice = max(bidPrice, b.searchCPCMinBidPrice)
		case model.CostTypeOCPC:
			if !b.useHistroy && itemCtx.CreativeMeta.ShouldOcpc {
				ocpxPrice := float64(itemCtx.CreativeMeta.ConversionPrice)
				bidPrice = itemCtx.PredictCVR * ocpxPrice * itemCtx.BF
			} else {
				bidPrice = max(bidPrice, b.searchOCPXMinBidPrice)
			}
		default:
			bidPrice = max(bidPrice, b.searchOCPXMinBidPrice)
		}
		itemCtx.BidPrice = bidPrice
	}
	return nil
}

func (b *searchBid) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) error {
	return errors.New("fallback not implemented")
}

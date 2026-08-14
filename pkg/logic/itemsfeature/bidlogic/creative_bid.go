package bidlogic

import (
	"fmt"
	"math"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativeBid struct{}

func NewCreativeBid() *creativeBid {
	return &creativeBid{}
}

func (b *creativeBid) Prepare() error { return nil }

func (b *creativeBid) Destroy() error { return nil }

func (b *creativeBid) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	if len(items) == 0 {
		return items, nil
	}
	zlCtx, _ := model.GetContext(ctx)
	reqCost := zlCtx.Request.GetTransmission().GetIsCost()
	results := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		cp, cd, err := b.cdCpMata(item)
		if err != nil {
			log.Error(env.Ctx(), err)
			continue
		}
		if cd.PredictCTR == 0 {
			continue
		}
		bidPrice := cp.PI.BidPrice
		miniBidPrice := logic.MinBidPriceV2
		switch cp.PI.TrafficSource {
		case model.TrafficSourceOutside:
			if cp.PI.OcpxType == logic.OcpxTypeOCPC && cp.PI.OcpxGoal == logic.OcpxGoalPluginClick && cd.OcpcBidPrice > 0 {
				bidPrice = cd.OcpcBidPrice
			}
			miniBidPrice = logic.MinBrightBidPrice
		case model.TrafficSourceInside:
			var bidDiscountFactor float64
			if cp.PI.OcpxType == logic.OcpxTypeOCPC && cp.PI.OcpxGoal == logic.OcpxGoalPluginClick && cd.OcpcBidPrice > 0 {
				bidPrice = cd.OcpcBidPrice
				bidDiscountFactor = 1
				miniBidPrice = logic.MinBrightBidPrice
			} else {
				bidPrice, bidDiscountFactor, _ = b.furtivelyPutCPCToOCPXBid(cp, cd)
			}
			bidPrice *= bidDiscountFactor
		}
		bidPrice *= cd.Lambda

		recallType := item.RecallType()[0]
		if recallType != macro.RecallType_Bid && recallType != macro.RecallType_WhiteList && reqCost == 1 && bidPrice < float64(miniBidPrice) {
			continue
		}
		cd.BidPrice = bidPrice
		results = append(results, item)
	}
	return results, nil
}

func (b *creativeBid) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	return items, nil
}

func (b *creativeBid) furtivelyPutCPCToOCPXBid(
	cp *model.CP,
	cd *model.ItemContext,
) (bp, bdf float64, isCtp bool) {
	bidPrice := cp.PI.BidPrice
	bidDiscountFactor := cd.BidDiscountFactor
	isCpcToOcpc := false
	if (cp.PI.CostType == logic.CostTypeCPC && cp.PI.AdBidPrice > logic.MinBidPriceV2) ||
		(cp.PI.CostType == logic.CostTypeOCPX && cp.PI.OcpxType == logic.OcpxTypeNONE && cp.PI.AdBidPrice > logic.MinBidPriceV2) ||
		(cp.PI.CostType == logic.CostTypeOCPX && cp.PI.OcpxType == logic.OcpxTypeOCPC) {
		if cd.OcpcBidPrice > 0 {
			bidPrice = math.Max(bidPrice, cd.OcpcBidPrice)
			bidDiscountFactor = 1
			isCpcToOcpc = true
		}
	}
	return bidPrice, bidDiscountFactor, isCpcToOcpc
}

func (b *creativeBid) cdCpMata(item *macro.Item) (*model.CP, *model.ItemContext, error) {
	cp := model.GetCP(item)
	var err error
	if cp == nil {
		err = fmt.Errorf("ocpcRanker item has no cp")
		return nil, nil, err
	}
	cd, ok := model.GetItemContext(item)
	if !ok {
		err = fmt.Errorf("ocpcRanker item has no cd")
		return nil, nil, err
	}
	return cp, cd, err
}

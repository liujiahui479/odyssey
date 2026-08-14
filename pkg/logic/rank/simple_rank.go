package rank

import "C"

import (
	"fmt"
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type simpleRanker struct {
	CtrUpperBounder float64
	CtrLowerBounder float64
}

func NewSimpleRanker(ctrUpperBounder, ctrLowerBounder float64) *simpleRanker {
	return &simpleRanker{
		CtrUpperBounder: ctrUpperBounder,
		CtrLowerBounder: ctrLowerBounder,
	}
}

func (o *simpleRanker) Prepare() error { return nil }
func (o *simpleRanker) Destroy() error { return nil }

func (o *simpleRanker) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	if len(items) == 0 {
		return items, nil
	}
	zlCtx, _ := model.GetContext(ctx)
	reqCost := zlCtx.Request.GetTransmission().GetIsCost()
	itemsByEcpm := make(ItemsByEcpm, 0, len(items))
	for _, item := range items {
		cp, cd, err := o.cdCpMata(item)
		if err != nil {
			log.Error(env.Ctx(), err)
			continue
		}
		if cd.PredictCTR == 0 {
			continue
		}
		cd.PredictCTR = min(max(cd.PredictCTR, o.CtrLowerBounder), o.CtrUpperBounder)
		bidPrice := cp.PI.BidPrice
		miniBidPrice := logic.MinBidPriceV2

		if reqCost == 1 && bidPrice < float64(miniBidPrice) {
			continue
		}
		cd.BidPrice = bidPrice
		ecpm := bidPrice * cd.PredictCTR
		cd.ECPM = ecpm
		cd.FinalScore = max(ecpm*cd.EcpmBoost, cd.ECPM)
		itemsByEcpm = append(itemsByEcpm, item)
	}
	sort.Sort(itemsByEcpm)
	return macro.ItemList(itemsByEcpm), nil
}

func (o *simpleRanker) Fallback(
	_ *macro.Env, _ *macro.Context,
	_ *macro.User, items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

func (o *simpleRanker) cdCpMata(item *macro.Item) (*model.CP, *model.ItemContext, error) {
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

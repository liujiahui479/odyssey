package rank

import "C"

import (
	"fmt"
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ItemsByEcpm []*macro.Item

func (p ItemsByEcpm) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p ItemsByEcpm) Len() int {
	return len(p)
}

func (p ItemsByEcpm) Less(i, j int) bool {
	csdi, oki := model.GetItemContext(p[i])
	csdj, okj := model.GetItemContext(p[j])
	if !oki || !okj {
		return false
	}
	return csdi.ECPM > csdj.ECPM
}

type ocpcRanker struct{}

func NewOCPCRanker() *ocpcRanker {
	return &ocpcRanker{}
}

func (o *ocpcRanker) Prepare() error { return nil }
func (o *ocpcRanker) Destroy() error { return nil }

func (o *ocpcRanker) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	if len(items) == 0 {
		return items, nil
	}
	itemsByEcpm := make(ItemsByEcpm, 0, len(items))
	for _, item := range items {
		cd, ok := model.GetItemContext(item)
		if !ok {
			log.Error(env.Ctx(), fmt.Errorf("ocpcRanker item has no cd"))
			continue
		}
		if cd.PredictCTR <= 0 || cd.BidPrice <= 0 {
			continue
		}
		ecpm := cd.BidPrice * cd.PredictCTR
		cd.ECPM = ecpm + cd.Allowance
		cd.FinalScore = max(ecpm*cd.EcpmBoost+cd.Allowance, cd.ECPM)
		itemsByEcpm = append(itemsByEcpm, item)
	}
	sort.Sort(itemsByEcpm)
	return macro.ItemList(itemsByEcpm), nil
}

func (o *ocpcRanker) Fallback(
	_ *macro.Env, _ *macro.Context,
	_ *macro.User, items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

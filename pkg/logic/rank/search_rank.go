package rank

import (
	"fmt"
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type searchRank struct{}

func NewSearchRank() *searchRank {
	return &searchRank{}
}

func (o *searchRank) Prepare() error { return nil }
func (o *searchRank) Destroy() error { return nil }

func (o *searchRank) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	if len(items) == 0 {
		return items, nil
	}
	itemsForRank := make(ItemsForRank, 0, len(items))
	for _, item := range items {
		cd, ok := model.GetItemContext(item)
		if !ok {
			err := fmt.Errorf("searchRanker item has no cd")
			log.Error(env.Ctx(), err)
		}
		cd.PredictCTR = 1.0
		bidPrice := cd.BidPrice

		if bidPrice <= 0 {
			continue
		}
		ecpm := bidPrice * cd.PredictCTR
		cd.ECPM = ecpm
		cd.FinalScore = max(ecpm*cd.EcpmBoost, cd.ECPM)
		itemsForRank = append(itemsForRank, item)
	}
	sort.Sort(itemsForRank)
	return macro.ItemList(itemsForRank), nil
}

func (o *searchRank) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	return items, nil
}

type ItemsForRank []*macro.Item

func (p ItemsForRank) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p ItemsForRank) Len() int {
	return len(p)
}

func (p ItemsForRank) Less(i, j int) bool {
	csdi, oki := model.GetItemContext(p[i])
	csdj, okj := model.GetItemContext(p[j])
	if !oki || !okj {
		return false
	}
	return csdi.ECPM > csdj.ECPM || (csdi.ECPM == csdj.ECPM && p[i].Score() > p[j].Score())
}

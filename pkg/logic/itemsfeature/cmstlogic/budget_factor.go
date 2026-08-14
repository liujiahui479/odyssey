package cmstlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/cmstdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type budgetFactor struct {
	kv db.KV[cmstdb.Key, float64]
}

func NewBudgetFactor(kv db.KV[cmstdb.Key, float64]) *budgetFactor {
	return &budgetFactor{kv: kv}
}

func (f *budgetFactor) Prepare() error { return nil }
func (f *budgetFactor) Destroy() error { return nil }

func (f *budgetFactor) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		cp := model.GetCP(item)
		k := cmstdb.Key{
			CostType:   cp.PI.CostType,
			CreativeID: item.CreativeID(),
		}
		bf, err := f.kv.Get(env.Ctx(), k)
		if err != nil {
			log.Warnf(env.Ctx(), "get budget factor failed: %v", err)
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		itemContext.BF = bf
	}
	return nil
}

func (f *budgetFactor) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

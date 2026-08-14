package itemsfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type custID struct {
	kv db.KV[int64, float64]
}

func NewCustID(kv db.KV[int64, float64]) *custID {
	return &custID{kv: kv}
}

func (f *custID) Prepare() error { return nil }
func (f *custID) Destroy() error { return nil }

func (f *custID) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	items.MapList(func(il macro.ItemList) {
		for _, item := range il {
			r, err := f.kv.Get(env.Ctx(), model.GetCP(item).PI.AdvertiserID)
			if err != nil {
				log.Errorf(env.Ctx(), "get cust[%d] feature error:%v", model.GetCP(item).PI.AdvertiserID, err)
				continue
			}
			itemContext, _ := model.GetItemContext(item)
			itemContext.EPluginCTR = r
		}
	}, 32)

	return nil
}

func (f *custID) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

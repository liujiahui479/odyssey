package itemsfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type expectedCpa struct {
	expCpaKV db.KV[int64, int64]
}

func NewCPA(kv db.KV[int64, int64]) *expectedCpa {
	return &expectedCpa{expCpaKV: kv}
}

func (f *expectedCpa) Prepare() error { return nil }
func (f *expectedCpa) Destroy() error { return nil }

func (f *expectedCpa) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		itemCtx, ok := model.GetItemContext(item)
		if !ok {
			continue
		}
		if !itemCtx.ShouldCpcToOcpc() {
			continue
		}

		expectedCPA, err := f.expCpaKV.Get(env.Ctx(), item.CreativeID())
		if err != nil {
			log.Warnf(env.Ctx(), "get [%d] CreativeExpCpaCache error:%v", item.CreativeID(), err)
		}
		itemCtx.CreativeMeta.CpcToOcpcConversionPrice = expectedCPA
	}
	return nil
}

func (f *expectedCpa) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

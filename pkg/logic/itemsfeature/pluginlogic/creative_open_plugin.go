package pluginlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativeOpenPluginID struct {
	kv db.KV[int64, bool]
}

func NewCreativeOpenPluginID(kv db.KV[int64, bool]) *creativeOpenPluginID {
	return &creativeOpenPluginID{
		kv: kv,
	}
}

func (f *creativeOpenPluginID) Prepare() error { return nil }
func (f *creativeOpenPluginID) Destroy() error { return nil }

func (f *creativeOpenPluginID) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		if openPluginID, err := f.kv.Get(env.Ctx(), item.CreativeID()); err != nil {
			log.Errorf(env.Ctx(), "get creative %+v plugin error:%v", item.CreativeID(), err)
			continue
		} else {
			itemContext, _ := model.GetItemContext(item)
			itemContext.OpenPlugin = openPluginID
		}
	}
	return nil
}

func (f *creativeOpenPluginID) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

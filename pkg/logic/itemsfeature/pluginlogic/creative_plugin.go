package pluginlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativePluginID struct {
	kv db.KV[int64, []string]
}

func NewCreativePluginID(kv db.KV[int64, []string]) *creativePluginID {
	return &creativePluginID{
		kv: kv,
	}
}

func (f *creativePluginID) Prepare() error { return nil }
func (f *creativePluginID) Destroy() error { return nil }

func (f *creativePluginID) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			continue
		}
		if pluginIDs, err := f.kv.Get(env.Ctx(), item.CreativeID()); err != nil {
			log.Errorf(env.Ctx(), "get creative %+v plugin error:%v", item.CreativeID(), err)
			continue
		} else {
			itemContext, _ := model.GetItemContext(item)
			itemContext.CreativeMeta.PluginIDs = pluginIDs
		}
	}
	return nil
}

func (f *creativePluginID) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

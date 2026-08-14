package pluginlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pluginActFeature struct {
	kv db.KV[string, string]
}

func NewPluginAct(kv db.KV[string, string]) *pluginActFeature {
	return &pluginActFeature{
		kv: kv,
	}
}

func (f *pluginActFeature) Prepare() error { return nil }
func (f *pluginActFeature) Destroy() error { return nil }

func (f *pluginActFeature) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		actMap := make(map[string]string, 0)
		for _, id := range itemContext.CreativeMeta.PluginIDs {
			if val, err := f.kv.Get(env.Ctx(), id); err != nil {
				log.Errorf(env.Ctx(), "get plugin %s stats failed: %v", id, err)
				continue
			} else {
				actMap[id] = val
			}
		}
		itemContext.CreativeMeta.PluginAct = actMap
	}
	return nil
}

func (f *pluginActFeature) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

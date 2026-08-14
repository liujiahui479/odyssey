package pluginlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pluginMaterialFeature struct {
	pluginMaterialKV db.KV[string, []*model.Material]
}

func NewPluginMaterialFeature(kv db.KV[string, []*model.Material]) *pluginMaterialFeature {
	return &pluginMaterialFeature{
		pluginMaterialKV: kv,
	}
}

func (f *pluginMaterialFeature) Prepare() error { return nil }
func (f *pluginMaterialFeature) Destroy() error { return nil }

func (f *pluginMaterialFeature) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			continue
		}
		itemCtx, ok := model.GetItemContext(item)
		if !ok {
			log.Errorf(env.Ctx(), "creative not found, creativeID: %d", item.CreativeID())
			continue
		}

		if itemCtx.SelectedPluginID == "" {
			continue
		}

		var materials []*model.Material
		var err error
		materials, err = f.pluginMaterialKV.Get(env.Ctx(), itemCtx.SelectedPluginID)
		if err != nil {
			log.Errorf(env.Ctx(), "get plugin material group [%s] failed: %v", itemCtx.SelectedPluginID, err)
			continue
		}

		itemCtx.CreativeMeta.Materials = &materials
	}
	return nil
}

func (f *pluginMaterialFeature) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

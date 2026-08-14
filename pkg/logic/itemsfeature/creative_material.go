package itemsfeature

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/materialgroupdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type materialGroup struct {
	materialGroupKV db.KV[materialgroupdb.Key, []*model.Material]

	auditMaterialGroupKV db.KV[materialgroupdb.Key, []*model.Material]

	noArticleImageChannels map[int64]struct{}
}

func NewMaterialGroup(
	materialGroupKV, auditMaterialGroupKV db.KV[materialgroupdb.Key, []*model.Material], noArticleImageChannels map[int64]struct{},
) *materialGroup {
	return &materialGroup{
		materialGroupKV:        materialGroupKV,
		auditMaterialGroupKV:   auditMaterialGroupKV,
		noArticleImageChannels: noArticleImageChannels,
	}
}

func (f *materialGroup) Prepare() error { return nil }
func (f *materialGroup) Destroy() error { return nil }

func (f *materialGroup) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("invalid context")
	}

	audit := model.NeedPushMaterial(zlCtx.Request)

	for _, item := range items {
		itemCtx, ok := model.GetItemContext(item)
		if !ok {
			log.Errorf(env.Ctx(), "creative not found, creativeID: %d", item.CreativeID())
			continue
		}

		var materials []*model.Material
		var err error
		if audit {

			materials, err = f.auditMaterialGroupKV.Get(env.Ctx(), materialgroupdb.Key{
				ChannelID:  zlCtx.Channel.ID,
				CreativeID: item.CreativeID(),
			})
		} else {

			materials, err = f.materialGroupKV.Get(env.Ctx(), materialgroupdb.Key{
				CreativeID:     item.CreativeID(),
				NoArticleImage: f.noArticleImage(zlCtx.Channel.ID),
			})
		}
		if err != nil {
			log.Errorf(env.Ctx(), "get material group [%d] failed: %v", item.CreativeID(), err)
			continue
		}
		itemCtx.CreativeMeta.Materials = &materials
	}
	return nil
}

func (f *materialGroup) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

func (f *materialGroup) noArticleImage(channelID int64) bool {
	_, ok := f.noArticleImageChannels[channelID]
	return ok
}

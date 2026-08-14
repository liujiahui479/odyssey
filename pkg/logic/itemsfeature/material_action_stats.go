package itemsfeature

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/materialstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type materialStats struct {
	kv db.KV[materialstatsdb.Key, map[string]string]
}

func NewMaterialStats(kv db.KV[materialstatsdb.Key, map[string]string]) *materialStats {
	return &materialStats{kv: kv}
}

func (f *materialStats) Prepare() error { return nil }
func (f *materialStats) Destroy() error { return nil }

func (f *materialStats) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return fmt.Errorf("context not found")
	}

	items.MapList(func(list macro.ItemList) { f.process(env, zlCtx.Channel.ID, list) }, 1<<6)
	return nil
}

func (f *materialStats) process(env *macro.Env, channelID int64, items macro.ItemList) {
	for _, item := range items {
		eventsStats, err := f.kv.Get(env.Ctx(), materialstatsdb.Key{
			CreativeID: item.CreativeID(),
			ChannelID:  channelID,
		})
		if err != nil {
			log.Errorf(env.Ctx(), "get creative %d stats failed: %v", item.CreativeID(), err)
			continue
		}

		itemCtx, _ := model.GetItemContext(item)
		itemCtx.CreativeMeta.MaterialAct = eventsStats
	}
}

func (f *materialStats) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

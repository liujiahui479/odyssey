package itemsfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativeStats struct {
	kv db.KV[int64, map[string]string]
}

func NewCreativeStats(kv db.KV[int64, map[string]string]) *creativeStats {
	return &creativeStats{kv: kv}
}

func (f *creativeStats) Prepare() error { return nil }
func (f *creativeStats) Destroy() error { return nil }

func (f *creativeStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		stats, err := f.kv.Get(env.Ctx(), item.CreativeID())
		if err != nil {
			log.Warnf(env.Ctx(), "get creative stats failed: %v", err)
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		itemContext.CreativeMeta.RealTimeStats = stats
	}
	return nil
}

func (f *creativeStats) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemList) error {
	return nil
}

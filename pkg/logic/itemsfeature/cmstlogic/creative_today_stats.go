package cmstlogic

import (
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/cmstdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativeTodayStats struct {
	kv     db.KV[cmstdb.Key, map[string]string]
	maxJfb float64
}

func NewCreativeTodayStats(kv db.KV[cmstdb.Key, map[string]string], maxJfb float64) *creativeTodayStats {
	return &creativeTodayStats{kv: kv, maxJfb: maxJfb}
}

func (f *creativeTodayStats) Prepare() error { return nil }
func (f *creativeTodayStats) Destroy() error { return nil }

func (f *creativeTodayStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zoneID := strconv.FormatInt(model.ZoneID, 10)
	productType := string(cmstdb.NORMAL)
	for _, item := range items {
		itemContext, _ := model.GetItemContext(item)
		if itemContext.CreativeMeta.ShouldCpcToOcpc {
			k := cmstdb.Key{
				CostType:    logic.CostTypeCPC,
				CreativeID:  item.CreativeID(),
				ZoneID:      zoneID,
				ProductType: productType,
			}
			stats, err := f.kv.Get(env.Ctx(), k)
			if err != nil {
				log.Warnf(env.Ctx(), "get creative today stats failed: %v", err)
				continue
			}
			jfb := f.maxJfb + 1
			cost, err1 := strconv.ParseFloat(stats["costs"], 64)
			if adBidPrices, ok := stats["ad_bid_prices"]; ok {
				if val, err2 := strconv.ParseFloat(adBidPrices, 64); err1 == nil && err2 == nil && val > 0.0 {
					jfb = cost / val
				}
			}
			itemContext.JfbGtMaxJfb = jfb > f.maxJfb
		}
	}
	return nil
}

func (f *creativeTodayStats) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

package bidlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type bidBoostFeature struct {
	kv              db.KV[int64, float64]
	defaultBidBoost float64
}

func NewBidBoostFeature(kv db.KV[int64, float64], defaultValue float64) *bidBoostFeature {
	return &bidBoostFeature{
		kv:              kv,
		defaultBidBoost: defaultValue,
	}
}

func (f *bidBoostFeature) Prepare() error { return nil }
func (f *bidBoostFeature) Destroy() error { return nil }

func (f *bidBoostFeature) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid && recallType != macro.RecallType_WhiteList {
			continue
		}
		bidBoost, err := f.kv.Get(env.Ctx(), item.CreativeID())
		if err != nil {
			log.Warnf(env.Ctx(), "get bid boost failed: %v", err)
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		itemContext.BidBoostFactor = f.defaultBidBoost
		if bidBoost > 0.0 {
			itemContext.BidBoostFactor = bidBoost
		}
	}
	return nil
}

func (f *bidBoostFeature) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

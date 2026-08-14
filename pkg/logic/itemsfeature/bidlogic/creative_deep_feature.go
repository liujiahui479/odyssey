package bidlogic

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/creativebidboostdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type creativeDeepFeature struct {
	creativeKV db.KV[int64, float64]
	userKV     db.KV[creativebidboostdb.Key, float64]
}

func NewCreativeDeepFeature(kv1 db.KV[int64, float64], kv2 db.KV[creativebidboostdb.Key, float64]) *creativeDeepFeature {
	return &creativeDeepFeature{
		creativeKV: kv1,
		userKV:     kv2,
	}
}

func (f *creativeDeepFeature) Prepare() error { return nil }
func (f *creativeDeepFeature) Destroy() error { return nil }

func (f *creativeDeepFeature) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	if user.MemberID() == 0 {
		return nil
	}

	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid && recallType != macro.RecallType_WhiteList {
			continue
		}
		creativeDeep, err := f.creativeKV.Get(env.Ctx(), item.CreativeID())
		if err != nil {
			log.Warnf(env.Ctx(), "get creative deep cvr failed: %v", err)
			continue
		}
		zlUser, ok := model.GetUser(user)
		if !ok {
			log.Warnf(env.Ctx(), "get creative user deep cvr failed: zlUser is not set")
		}
		creativeDeepUser, err := f.userKV.Get(env.Ctx(), creativebidboostdb.Key{
			CreativeID: item.CreativeID(),
			MemberID:   zlUser.OneID,
		})
		if err != nil {
			log.Warnf(env.Ctx(), "get creative user deep cvr failed: %v", err)
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		itemContext.CreativeDeep = creativeDeep
		itemContext.CreativeDeepUser = creativeDeepUser
	}
	return nil
}

func (f *creativeDeepFeature) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

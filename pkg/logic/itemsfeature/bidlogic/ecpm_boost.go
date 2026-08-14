package bidlogic

import (
	"math"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ecpmBoost struct{}

func NewEcpmBoost() *ecpmBoost {
	return &ecpmBoost{}
}

func (f *ecpmBoost) Prepare() error { return nil }
func (f *ecpmBoost) Destroy() error { return nil }

func (f *ecpmBoost) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	u, _ := model.GetUser(user)
	userTagsMap := u.Tags

	items.MapList(func(il macro.ItemList) {
		for _, item := range il {
			itemContext, _ := model.GetItemContext(item)
			itemTags := itemContext.Tags
			interNum := intersectNum(userTagsMap[model.BayesFirst], itemTags[model.BayesFirst])
			interNum += intersectNum(userTagsMap[model.Theme], itemTags[model.Theme])
			interNum += intersectNum(userTagsMap[model.InterestWord], itemTags[model.InterestWord])
			itemContext.EcpmBoost = 1.0 + math.Log(1.0+interNum)
			if interNum > 0 {
				statsd.TimeInMilliseconds(metrics.Prefix+".ecpm.boost", itemContext.EcpmBoost)
			}
			statsd.TimeInMilliseconds(metrics.Prefix+".ecpm.all_boost", itemContext.EcpmBoost)
		}
	}, 32)

	return nil
}

func (f *ecpmBoost) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

func intersectNum(left, right []int64) float64 {
	if left == nil || right == nil {
		return 0.0
	}
	elems := make(map[int64]bool)
	for _, item := range left {
		if _, ok := elems[item]; !ok {
			elems[item] = true
		}
	}
	nums := 0.0
	for _, item := range right {
		if _, ok := elems[item]; ok {
			nums += 1
		}
	}
	return nums
}

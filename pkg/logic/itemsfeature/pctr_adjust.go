package itemsfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pctrAdjust struct {
	ratio float64
}

func NewPCtrAdjust(ratio float64) *pctrAdjust {
	return &pctrAdjust{ratio: ratio}
}

func (f *pctrAdjust) Prepare() error { return nil }
func (f *pctrAdjust) Destroy() error { return nil }

func (f *pctrAdjust) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	items.MapList(func(il macro.ItemList) {
		for _, item := range il {
			itemContext, _ := model.GetItemContext(item)
			itemContext.PredictCTR *= f.ratio
		}
	}, 32)

	return nil
}

func (f *pctrAdjust) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

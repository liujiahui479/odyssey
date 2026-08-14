package itemsfeature

import (
	"errors"
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type contentPredictScore struct {
	kv db.KV[string, float64]
}

func NewContentPredictScore(kv db.KV[string, float64]) *contentPredictScore {
	return &contentPredictScore{kv: kv}
}

func (f *contentPredictScore) Prepare() error { return nil }
func (f *contentPredictScore) Destroy() error { return nil }

func (f *contentPredictScore) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("invalid context")
	}
	channel := zlCtx.Channel
	channelPosID := strconv.FormatInt(channel.ID, 10) + ":" + channel.PosID
	items.MapList(func(il macro.ItemList) {
		for _, item := range il {
			itemContext, _ := model.GetItemContext(item)
			r, err := f.kv.Get(env.Ctx(), channelPosID+":"+itemContext.ContentKey)
			if err != nil {
				log.Errorf(env.Ctx(), "get content predict score [%v] feature error:%v", item.ContentUnit(), err)
				continue
			}
			itemContext.AvgFinishRatio = r
		}
	}, 5)
	return nil
}

func (f *contentPredictScore) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

package globalfeature

import (
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type channelBonusFactor struct {
	bonusKV db.KV[int64, float64]
}

// Deprecated: 应业务方要求下线功能，保利润率，当前不做功于插件成本.
func NewChannelBonusFactor(bonusKV db.KV[int64, float64]) *channelBonusFactor {
	return &channelBonusFactor{bonusKV: bonusKV}
}

func (f *channelBonusFactor) Prepare() error { return nil }
func (f *channelBonusFactor) Destroy() error { return nil }

func (f *channelBonusFactor) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("zleague context not found")
	}
	channel := zlCtx.Channel
	factor, err := f.bonusKV.Get(env.Ctx(), channel.ID)
	if err != nil {
		return fmt.Errorf("get channel %d bonus factor error: %w", channel.ID, err)
	}
	channel.BonusFactor = factor
	return nil
}

func (f *channelBonusFactor) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

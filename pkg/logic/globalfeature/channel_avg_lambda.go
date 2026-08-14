package globalfeature

import (
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type channelAvgLambda struct {
	kv          db.KV[string, float64]
	lambdaRatio float64
}

func NewChannelAvgLambda(kv db.KV[string, float64], lambdaRatio float64) *channelAvgLambda {
	return &channelAvgLambda{
		kv:          kv,
		lambdaRatio: 1 / lambdaRatio,
	}
}

func (f *channelAvgLambda) Prepare() error { return nil }
func (f *channelAvgLambda) Destroy() error { return nil }

func (f *channelAvgLambda) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("zleague context not found")
	}
	if val, ok := ctx.AbParams()["zl_rank"]; ok && val == "3" {
		zlCtx.ChannelAvgLambda = f.lambdaRatio
		return nil
	}
	channelID := strconv.FormatInt(zlCtx.Channel.ID, 10)
	val, err := f.kv.Get(env.Ctx(), channelID+":origin")
	if err != nil {
		return fmt.Errorf("get channel %s avg lambda error: %w", channelID, err)
	}
	if val > 0.0 {
		zlCtx.ChannelAvgLambda = val
	}
	return nil
}

func (f *channelAvgLambda) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

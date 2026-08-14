package itemsfilter

import (
	"errors"
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ctrThreshold struct {
	posThreshold map[string]float64
}

func NewCtrThreshold(posThreshold map[string]float64) *ctrThreshold {
	return &ctrThreshold{posThreshold: posThreshold}
}

func (b *ctrThreshold) Prepare() error { return nil }
func (b *ctrThreshold) Destroy() error { return nil }

func (b *ctrThreshold) tryGetThreshold(channelID, posID string) float64 {
	if channelPosVal, ok := b.posThreshold[channelID+posID]; ok {
		return channelPosVal
	} else if posVal, ok := b.posThreshold[posID]; ok {
		return posVal
	} else if channelVal, ok := b.posThreshold[channelID]; ok {
		return channelVal
	}
	return -1.0
}

func (b *ctrThreshold) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return items, errors.New("invalid context")
	}
	channel := zlCtx.Channel
	channelID := strconv.FormatInt(channel.ID, 10)
	posID := channel.PosID
	threshold := b.tryGetThreshold(channelID, posID)
	if threshold < 0.0 {
		return items, nil
	}
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		i, _ := model.GetItemContext(item)
		if i.PredictCTR >= threshold {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *ctrThreshold) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

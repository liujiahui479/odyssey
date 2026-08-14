package bidlogic

import (
	"errors"
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type bidBoostForPlugin struct {
	bidBoost map[string]float64
}

func NewBidBoostForPlugin(bidBoost map[string]float64) *bidBoostForPlugin {
	return &bidBoostForPlugin{bidBoost: bidBoost}
}

func (b *bidBoostForPlugin) Prepare() error { return nil }
func (b *bidBoostForPlugin) Destroy() error { return nil }

func (b *bidBoostForPlugin) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return errors.New("invalid context")
	}
	channel := zlCtx.Channel
	channelID := strconv.FormatInt(channel.ID, 10)
	posID := channel.PosID
	finalBidBoost := b.tryGetBidboost(channelID, posID)
	if finalBidBoost == 1.0 {
		return nil
	}
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		itemContext.BidPrice *= finalBidBoost
		ecpmBeforeBonus := itemContext.ECPM - itemContext.Allowance
		itemContext.ECPM = ecpmBeforeBonus*finalBidBoost + itemContext.Allowance
	}
	return nil
}

func (b *bidBoostForPlugin) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

func (b *bidBoostForPlugin) tryGetBidboost(channelID, posID string) float64 {
	if channelPosVal, ok := b.bidBoost[channelID+posID]; ok {
		return channelPosVal
	} else if posVal, ok := b.bidBoost[posID]; ok {
		return posVal
	} else if channelVal, ok := b.bidBoost[channelID]; ok {
		return channelVal
	}
	return 1.0
}

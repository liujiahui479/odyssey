package bidlogic

import (
	"errors"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pluginPrerollBid struct{}

func NewPluginPreroollBid() *pluginPrerollBid {
	return &pluginPrerollBid{}
}

func (p *pluginPrerollBid) Prepare() error { return nil }

func (p *pluginPrerollBid) Destroy() error { return nil }

func (p *pluginPrerollBid) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) error {
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			continue
		}
		itemCtx, ok := model.GetItemContext(item)
		if !ok || itemCtx == nil || itemCtx.SelectedPluginID == "" {
			continue
		}
		itemCtx.Lambda = 1.0
		ocpxPrice := float64(itemCtx.CreativeMeta.ConversionPrice)
		pCVR := itemCtx.PredictCVR
		if pair, ok := itemCtx.CreativeMeta.PluginAct[itemCtx.SelectedPluginID]; ok {
			if split := strings.Split(pair, ":"); len(split) == 2 {
				if view, err := strconv.ParseFloat(split[1], 64); err == nil && view > 0 {
					click, _ := strconv.ParseFloat(split[0], 64)
					pCVR = click / view
				}
			}
		}

		itemCtx.OcpcBidPrice = ocpxPrice * pCVR
	}
	return nil
}

func (p *pluginPrerollBid) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) error {
	return errors.New("fallback not implemented")
}

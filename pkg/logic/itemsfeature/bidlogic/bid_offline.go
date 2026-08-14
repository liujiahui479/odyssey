package bidlogic

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type zplusBidOffline struct{}

func NewZplusBidOffline() *zplusBidOffline {
	return &zplusBidOffline{}
}

func (zb *zplusBidOffline) Prepare() error { return nil }

func (zb *zplusBidOffline) Destroy() error { return nil }

func (zb *zplusBidOffline) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) error {
	for _, item := range items {
		itemCtx, ok := model.GetItemContext(item)
		if !ok || itemCtx == nil {
			continue
		}
		var bidPrice float64

		if itemCtx.CreativeMeta.ShouldOcpc {
			ocpxPrice := float64(itemCtx.CreativeMeta.ConversionPrice)
			bidPrice = itemCtx.PredictCVR * ocpxPrice * itemCtx.BF
			if bidPrice <= 0.0 {
				statsd.Increment(metrics.Prefix + ".cmst.ocpc.zero_bid_price")
			}
		} else if itemCtx.CreativeMeta.ShouldCpcToOcpc {
			ocpxPrice := float64(itemCtx.CreativeMeta.CpcToOcpcConversionPrice)
			bidPrice = itemCtx.PredictCVR * ocpxPrice * itemCtx.BF
			if itemCtx.JfbGtMaxJfb {
				bidPrice = min(bidPrice, float64(itemCtx.CreativeMeta.Price))
			}
			if bidPrice <= 0.0 {
				statsd.Increment(metrics.Prefix + ".cmst.cpc.zero_bid_price")
			}
		}

		itemCtx.OcpcBidPrice = bidPrice
		if itemCtx.CreativeMeta.ShouldCpcToOcpc && itemCtx.CreativeMeta.CpcToOcpcConversionPrice > 0 {
			itemCtx.CpcToOcpcConversionPrice = itemCtx.CreativeMeta.CpcToOcpcConversionPrice
		}
		itemCtx.CP.PI.OcpxPrice = zb.handlerOcpxPrice(itemCtx)
	}
	return nil
}

func (zb *zplusBidOffline) handlerOcpxPrice(itemCtx *model.ItemContext) float64 {
	p := itemCtx.CP.PI
	if itemCtx.CP.PI.TrafficSource == model.TrafficSourceInside &&
		(int32(p.CostType) == int32(model.CostTypeCPC) || !(int32(p.CostType) == int32(model.CostTypeOCPX) && int32(p.OcpxType) == int32(odysseus.OcpxType_OCPC) &&
			p.OcpxGoal == int64(ad.OcpxGoalEnum_PLUGIN_CLICK))) && itemCtx.CpcToOcpcConversionPrice > 0 {
		return float64(itemCtx.CpcToOcpcConversionPrice)
	}
	return p.OcpxPrice
}

func (zb *zplusBidOffline) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) error {
	return errors.New("fallback not implemented")
}

func min(i, j float64) float64 {
	if i <= j {
		return i
	}
	return j
}

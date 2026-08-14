package bidlogic

import (
	"math"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type bidBoost struct {
	pctrExpo      float64
	pcvrExpo      float64
	pDeepUserExpo float64
	pDeepExpo     float64
	lambdaFloor   float64
	lambdaCeil    float64
}

func NewBidBoost(lowerBounder, upperBounder, pctrExpo, pcvrExpo, pDeepUserExpo, pDeepExpo float64) *bidBoost {
	return &bidBoost{
		lambdaFloor:   lowerBounder,
		lambdaCeil:    upperBounder,
		pctrExpo:      pctrExpo,
		pcvrExpo:      pcvrExpo,
		pDeepUserExpo: pDeepUserExpo,
		pDeepExpo:     pDeepExpo,
	}
}

func (f *bidBoost) Prepare() error { return nil }
func (f *bidBoost) Destroy() error { return nil }

func (f *bidBoost) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		itemContext, _ := model.GetItemContext(item)
		if bidBoostFactor := itemContext.BidBoostFactor; bidBoostFactor > 0.0 {
			creativeDeep, creativeDeepUser := itemContext.CreativeDeep, itemContext.CreativeDeepUser
			if item.BootFactor() > 0.0 && creativeDeep > 0.0 && creativeDeepUser > 0.0 {
				lambda := creativeDeepUser / creativeDeep
				statsd.TimeInMilliseconds(metrics.Prefix+".bidboost.lambda_origin", lambda)
				lambda = math.Pow(lambda, itemContext.PredictCTR*f.pctrExpo+itemContext.PredictCVR*f.pcvrExpo+creativeDeepUser*f.pDeepUserExpo+creativeDeep*f.pDeepExpo)
				statsd.TimeInMilliseconds(metrics.Prefix+".bidboost.lambda_pow", lambda)
				lambda = f.clipBidBoost(lambda * bidBoostFactor)
				statsd.TimeInMilliseconds(metrics.Prefix+".bidboost.boost_factor", bidBoostFactor)
				statsd.TimeInMilliseconds(metrics.Prefix+".bidboost.boost_factor_final", lambda)
				bidBoostFactor = lambda
			}
			if item.BootFactor() <= 0.0 {
				statsd.Increment(metrics.Prefix + ".bidboost.not_crowID")
			}
			if creativeDeep <= 0.0 {
				statsd.Increment(metrics.Prefix + ".bidboost.creative_score_empty")
			}
			if creativeDeepUser <= 0.0 {
				statsd.Increment(metrics.Prefix + ".bidboost.creative_user_score_empty")
			}
			itemContext.BidPrice *= bidBoostFactor
			ecpmBeforeBonus := itemContext.ECPM - itemContext.Allowance
			itemContext.ECPM = ecpmBeforeBonus*bidBoostFactor + itemContext.Allowance
		}
	}
	return nil
}

func (f *bidBoost) clipBidBoost(lambda float64) float64 {
	if lambda > f.lambdaCeil {
		return f.lambdaCeil
	}
	if lambda < f.lambdaFloor {
		return f.lambdaFloor
	}
	return lambda
}

func (f *bidBoost) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

package itemsfilter

import (
	"math/rand"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	strategysdk "git.in.zhihu.com/strategy-platform/strategy-sdk-golang"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	rand2 "git.in.zhihu.com/commercial/zplus-odyssey/pkg/rand"
)

type platform struct {
	sdk    *strategysdk.StrategyVersionData
	r      *rand.Rand
	action string
}

func NewPlatform(sdk *strategysdk.StrategyVersionData, action string) (*platform, error) {
	return &platform{
		sdk:    sdk,
		r:      rand.New(rand2.NewLockSource()),
		action: action,
	}, nil
}

func (b *platform) Prepare() error { return nil }
func (b *platform) Destroy() error { return nil }

func (b *platform) Process(env *macro.Env, ctx *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	r := b.r.Intn(RandNum)
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		actualValues := b.extractAttributeMap(ctx, item, b.action, r)
		s := b.sdk.ChooseStrategy(b.action, actualValues)
		if s != nil {
			if r < StrategyPlatformLogRate {
				env.GF().Increament("zplus-odyssey.%s.strategy.%s.action.%s.%d.count", env.AppName(), s.Name, s.Result.ActionName, item.CreativeID())
			}
			continue
		}
		res = append(res, item)
	}
	return res, nil
}

func (b *platform) extractAttributeMap(ctx *macro.Context, item *macro.Item, action string, num int) map[string]interface{} {
	cp := model.GetCP(item)
	ctxCtx, _ := model.GetContext(ctx)
	itemCtx, _ := model.GetItemContext(item)
	switch action {
	case "budget_filter":
		return map[string]interface{}{
			"channel_budget_level":     ctxCtx.Channel.BudgetLevel,
			"channel_low_budget_level": ctxCtx.Channel.LowBudget,
			"zplus_serving_level":      cp.PI.ServingLevel,
			"zoca_serving_level":       cp.PI.ZocaServingLevel,
			"serving_level":            itemCtx.ZocaServingLevel,
			"precise_serving_level":    itemCtx.PreciseServingLevel,
			"random_budget":            num,
			"traffic_source":           cp.PI.TrafficSource,
		}
	case "post_filter":
		return map[string]interface{}{
			"boot_factor":        item.BootFactor(),
			"creative_deep":      itemCtx.CreativeDeep,
			"creative_deep_user": itemCtx.CreativeDeepUser,
		}
	case "adjust_filter":
		return map[string]interface{}{
			"zplus_serving_level":   cp.PI.ServingLevel,
			"zoca_serving_level":    cp.PI.ZocaServingLevel,
			"precise_serving_level": itemCtx.PreciseServingLevel,
			"cost":                  itemCtx.Cost,
		}
	case "filter":
		return map[string]interface{}{
			"traffic_source": cp.PI.TrafficSource,
			"cost_type":      cp.PI.CostType,
			"bid_price":      cp.PI.BidPrice,
			"ocpx_status":    cp.PI.OcpxType,
			"placement":      cp.CI.Placement,
			"zm_status":      cp.CI.ZmStatus,
			"content_type":   cp.CI.ContentType,
			"zone_ids":       itemCtx.ZoneIDs,
			"zone_bid_valid": itemCtx.BidFactorZoca.Valid,
			"agent_id":       cp.PI.AgentID,
		}
	}
	return map[string]interface{}{}
}

func (b *platform) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

package itemsfeature

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/samber/lo"
)

type experiment struct {
	scene         string
	name          string
	defaultRanker common.ItemsFeature
	strategies    []ExpStrategy
}

type ExpStrategy struct {
	Value  string
	Ranker common.ItemsFeature
}

func NewExperiment(scene, name string, defaultFeature common.ItemsFeature, strategies []ExpStrategy) *experiment {
	return &experiment{
		scene:         scene,
		name:          name,
		defaultRanker: defaultFeature,
		strategies:    strategies,
	}
}

func (r *experiment) Prepare() error { return nil }
func (r *experiment) Destroy() error { return nil }

func (r *experiment) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	feature, err := r.findFeature(ctx)
	if err != nil {
		if r.defaultRanker != nil {
			return r.defaultRanker.Process(env, ctx, user, items)
		}
		return err
	}
	return feature.Process(env, ctx, user, items)
}

func (r *experiment) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	strategy, err := r.findFeature(ctx)
	if err != nil {
		if r.defaultRanker != nil {
			return r.defaultRanker.Fallback(env, ctx, user, items)
		}
		return err
	}
	return strategy.Fallback(env, ctx, user, items)
}

func (r *experiment) findFeature(ctx *macro.Context) (common.ItemsFeature, error) {
	value, ok := ctx.AbParams()[r.name]
	if !ok {
		return nil, fmt.Errorf("can not find experiment %s", r.scene)
	}
	strategy, ok := lo.Find(r.strategies, func(strategy ExpStrategy) bool {
		return strategy.Value == value
	})
	if !ok {
		return nil, fmt.Errorf("can not find strategy for experiment %s", r.name)
	}
	return strategy.Ranker, nil
}

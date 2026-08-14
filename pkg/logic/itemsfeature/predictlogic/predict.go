package predictlogic

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

type predictor struct {
	cli serving.PredictServiceClient

	model          string
	timeout        time.Duration
	fillResultFunc func(*serving.PredictResponse, macro.ItemList)
}

func NewPredictor(cli serving.PredictServiceClient, model string, timeout time.Duration, cvrModel bool) *predictor {
	if cvrModel {
		return &predictor{
			cli:            cli,
			model:          model,
			timeout:        timeout,
			fillResultFunc: fillCvrResult,
		}
	} else {
		return &predictor{
			cli:            cli,
			model:          model,
			timeout:        timeout,
			fillResultFunc: fillResult,
		}
	}
}

func (p *predictor) Prepare() error { return nil }

func (p *predictor) Destroy() error { return nil }

func (p *predictor) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {

	featureSet, err := BuildFeatureSet(ctx, user, items)
	if err != nil {
		return fmt.Errorf("build feature set failed: %w", err)
	}

	c := env.Ctx()
	if p.timeout > 0 {

		innerContext, cancel := context.WithTimeout(context.Background(), p.timeout)
		defer cancel()
		c = innerContext
	}

	req := &serving.PredictRequest{ModelName: p.model, Request: featureSet}
	resp, err := p.cli.PredictModel(c, req)
	if err != nil {
		return nil //nolint:nilerr // ignore this error
	}

	p.fillResultFunc(resp, items)
	return nil
}

func (p *predictor) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemList) error {
	return nil
}

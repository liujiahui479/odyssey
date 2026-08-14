package resource

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/pipeline"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

func (r *Resource) GetPipeline(name string) (*pipeline.PipeLine, error) {
	pipeLine, ok := r.Pipeline[name]
	if ok {
		return pipeLine, nil
	}
	opt, ok := lo.Find(r.options.Pipeline, func(opt options.Pipeline) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	pipeLine, err = r.NewPipeline(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Pipeline[name] = pipeLine
	return pipeLine, nil
}

func (r *Resource) NewPipeline(res options.Pipeline) (*pipeline.PipeLine, error) {
	p := pipeline.NewPipeLine(res.Name)
	p.Timeout(res.Timeout)
	for _, name := range res.Stages {
		stage, err := r.GetStage(name)
		if err != nil {
			return nil, err
		}
		p.AddStage(stage)
	}
	if !p.Schedulable() {
		return nil, fmt.Errorf("pipeline is not schedulable")
	}
	return p, nil
}

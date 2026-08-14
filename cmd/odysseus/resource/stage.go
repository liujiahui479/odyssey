package resource

import (
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/framework/pipeline/stage"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

func (r *Resource) GetStage(name string) (*stage.Stage, error) {
	stage, ok := r.Stage[name]
	if ok {
		return stage, nil
	}
	opt, ok := lo.Find(r.options.Stage, func(opt options.Stage) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(opt.Name)
	}
	var err error
	stage, err = r.NewStage(opt)
	if err != nil {
		return nil, createResourceError(opt.Name, err)
	}
	r.Stage[opt.Name] = stage
	return stage, nil
}

func (r *Resource) NewStage(opt options.Stage) (*stage.Stage, error) {
	execMode, err := ParseExecMode(opt.ExecMode)
	if err != nil {
		return nil, err
	}
	s := stage.NewStage(opt.Name, execMode)
	for _, logic := range opt.Logics {
		if err = r.AddLogic(s, logic); err != nil {
			return nil, fmt.Errorf("failed to add logic: %w", err)
		}
	}
	return s, nil
}

func ParseExecMode(mode string) (stage.ExecMode, error) {
	switch mode {
	case "sequential":
		return stage.ExecModeSequential, nil
	case "concurrent":
		return stage.ExecModeConcurrent, nil
	}
	return 0, fmt.Errorf("unknown exec mode: %s", mode)
}

func (r *Resource) AddLogic(s *stage.Stage, opt *options.SelectLogic) (err error) {
	var logic any
	switch opt.LogicType {
	case macro.LogicType_GlobalFeature:
		logic, err = r.GetGlobalFeature(opt.Name)
	case macro.LogicType_GlobalProcessor:
		return errors.New("not support global processor")
	case macro.LogicType_ItemFilter:
		return errors.New("not support item filter")
	case macro.LogicType_ItemFeature:
		return errors.New("not support item feature")
	case macro.LogicType_ItemProcessor:
		return errors.New("not support item processor")
	case macro.LogicType_ItemsFilter:
		logic, err = r.GetItemsFilter(opt.Name)
	case macro.LogicType_ItemsFeature:
		logic, err = r.GetItemsFeature(opt.Name)
	case macro.LogicType_ItemsProcessor:
		logic, err = r.GetItemsProcessor(opt.Name)
	case macro.LogicType_Merger:
		logic, err = r.GetMerger(opt.Name)
	case macro.LogicType_Rank:
		logic, err = r.GetRank(opt.Name)
	case macro.LogicType_Recall:
		logic, err = r.GetRecall(opt.Name)
	default:
		return fmt.Errorf("unknown logic type: %v", opt.LogicType)
	}
	if err != nil {
		return err
	}
	if logic == nil {
		return resourceNotFoundError(opt.Name)
	}
	if opt.Async {
		s.AddAsyncLogic(opt.Name, opt.LogicType, logic, opt.Blacklist, opt.Whitelist)
	} else {
		s.AddLogic(opt.Name, opt.LogicType, logic, opt.Blacklist, opt.Whitelist)
	}
	return nil
}

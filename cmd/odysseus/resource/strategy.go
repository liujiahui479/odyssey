package resource

import (
	"fmt"
	"os"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	strategysdk "git.in.zhihu.com/strategy-platform/strategy-sdk-golang"
	"github.com/panjf2000/ants/v2"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func (r *Resource) GetStrategy(name string) (*strategysdk.StrategyVersionData, error) {
	st, ok := r.Strategy[name]
	if ok {
		return st, nil
	}
	opt, ok := lo.Find(r.options.Strategy, func(opt options.Resource[options.Strategy]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	st, err = r.NewStrategy(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Strategy[name] = st
	return st, nil
}

func (r *Resource) NewStrategy(res options.Resource[options.Strategy]) (*strategysdk.StrategyVersionData, error) {
	opt := res.Options
	switch res.Driver {
	case "sdk":
		client := strategysdk.NewStrategyVersionData()
		if os.Getenv("ZAE_DEPLOY_STAGE") == "office" {
			if _, err := client.RegisterStruct(opt.APPID, opt.UserTermID, 0, &macro.User{}); err != nil {
				return nil, fmt.Errorf("regist user term: %w", err)
			}

			if _, err := client.RegisterStruct(opt.APPID, opt.ItemTermID, 0, &macro.Item{}); err != nil {
				return nil, fmt.Errorf("regist item term: %w", err)
			}

			if _, err := client.RegisterStruct(opt.APPID, opt.ItemTermID, 0, &model.PromotionInfo{}); err != nil {
				return nil, fmt.Errorf("regist item term: %w", err)
			}

			if _, err := client.RegisterStruct(opt.APPID, opt.ItemTermID, 0, &model.CreativeInfo{}); err != nil {
				return nil, fmt.Errorf("regist item term: %w", err)
			}

			if _, err := client.RegisterStruct(opt.APPID, opt.ItemTermID, 0, &model.ItemContext{}); err != nil {
				return nil, fmt.Errorf("regist item term: %w", err)
			}

			if _, err := client.RegisterStruct(opt.APPID, opt.ContextTermID, 0, &model.Context{}); err != nil {
				return nil, fmt.Errorf("regist context term: %w", err)
			}
		}

		_ = ants.Submit(func() {
			for {
				client.PullStrategies(opt.APPID)
				time.Sleep(time.Minute)
			}
		})
		return client, nil
	default:
		return nil, unknownDriverError(res.Driver)
	}
}

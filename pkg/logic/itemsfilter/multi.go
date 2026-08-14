package itemsfilter

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type multiFilter struct {
	filters []common.ItemsFilter
}

func NewMultiFilter(filters ...common.ItemsFilter) *multiFilter {
	return &multiFilter{filters: filters}
}

func (f *multiFilter) Prepare() error { return nil }
func (f *multiFilter) Destroy() error { return nil }

func (f *multiFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	for _, filter := range f.filters {
		filtered, err := filter.Process(env, ctx, user, items)
		if err != nil {
			log.Errorf(env.Ctx(), "filter error: %v", err)
			continue
		}
		items = filtered
	}
	return items, nil
}

func (f *multiFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return nil, errors.New("fallback not implemented")
}

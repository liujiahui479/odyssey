package itemsfeature

import (
	"sync"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/panjf2000/ants/v2"
)

type paginator struct {
	source common.ItemsFeature

	pageSize int
}

func NewPaginator(source common.ItemsFeature, pageSize int) *paginator {
	return &paginator{
		source:   source,
		pageSize: pageSize,
	}
}

func (p *paginator) Prepare() error { return nil }
func (p *paginator) Destroy() error { return nil }

func (p *paginator) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	group := make([]macro.ItemList, 0, len(items)/p.pageSize+1)
	for i := 0; i < len(items); i += p.pageSize {
		end := i + p.pageSize
		if end > len(items) {
			end = len(items)
		}
		group = append(group, items[i:end])
	}

	wg := sync.WaitGroup{}
	wg.Add(len(group))

	for _, subList := range group {
		list := subList
		_ = ants.Submit(func() {
			defer wg.Done()
			if len(list) == 0 {
				return
			}
			if err := p.source.Process(env, ctx, user, list); err != nil {
				log.Errorf(env.Ctx(), "paginator source process error: %v", err)
				return
			}
		})
	}
	wg.Wait()
	return nil
}

func (p *paginator) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

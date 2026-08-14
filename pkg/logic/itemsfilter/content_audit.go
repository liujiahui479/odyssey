package itemsfilter

import (
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type contentAuditFilter struct {
	unAuditItemsKV db.KV[int64, map[string]bool]
}

func NewContentAuditFilter(kv db.KV[int64, map[string]bool]) *contentAuditFilter {
	return &contentAuditFilter{
		unAuditItemsKV: kv,
	}
}

func (f *contentAuditFilter) Prepare() error { return nil }
func (f *contentAuditFilter) Destroy() error { return nil }

func (f *contentAuditFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return items, errors.New("invalid context")
	}
	vMap, err := f.unAuditItemsKV.Get(env.Ctx(), zlCtx.Channel.ID)
	if err != nil || vMap == nil {
		return items, err
	}
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		if !vMap[fmt.Sprintf("%d:%d", item.ContentType(), item.ContentID())] {
			res = append(res, item)
		}
	}
	return res, nil
}

func (f *contentAuditFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

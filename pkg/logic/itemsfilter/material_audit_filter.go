package itemsfilter

import (
	"errors"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type materialAuditFilter struct{}

func NewMaterialAuditFilter() *materialAuditFilter {
	return &materialAuditFilter{}
}

func (b *materialAuditFilter) Prepare() error { return nil }
func (b *materialAuditFilter) Destroy() error { return nil }

func (b *materialAuditFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	zlCtx, ok := model.GetContext(ctx)
	if !ok {
		return items, errors.New("invalid context")
	}
	if audit := model.NeedPushMaterial(zlCtx.Request); !audit {
		return items, nil
	}
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		i, _ := model.GetItemContext(item)
		if mats := i.CreativeMeta.Materials; mats != nil && len(*mats) > 0 {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *materialAuditFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

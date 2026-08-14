package itemsfilter

import (
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type uniq struct{}

func NewUniq() (*uniq, error) {
	return &uniq{}, nil
}

func (b *uniq) Prepare() error { return nil }
func (b *uniq) Destroy() error { return nil }

func (b *uniq) Process(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	itsm := lo.GroupBy(items, func(item *macro.Item) macro.ContentUnit {
		return *item.ContentUnit()
	})

	res := make(macro.ItemList, 0, len(items))
	for _, its := range itsm {
		if len(its) == 1 {
			res = append(res, its...)
		} else {
			sort.Slice(its, func(i, j int) bool {
				csdi, oki := model.GetItemContext(its[i])
				csdj, okj := model.GetItemContext(its[j])
				if !oki || !okj {
					return false
				}
				if csdi.CreativeMeta == nil || csdj.CreativeMeta == nil {
					return csdi.BidPrice > csdj.BidPrice
				}

				return len(csdi.CreativeMeta.PluginIDs) > len(csdj.CreativeMeta.PluginIDs) || csdi.BidPrice > csdj.BidPrice
			})
			res = append(res, its[0])
		}
	}
	return res, nil
}

func (b *uniq) Fallback(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

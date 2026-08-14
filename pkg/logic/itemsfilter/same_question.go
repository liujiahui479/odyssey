package itemsfilter

import (
	"sort"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type sameQuestionFilter struct{}

func NewSameQuestionFilter() *sameQuestionFilter {
	return &sameQuestionFilter{}
}

func (s *sameQuestionFilter) Prepare() error { return nil }
func (s *sameQuestionFilter) Destroy() error { return nil }

func (s *sameQuestionFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	res := make(macro.ItemList, 0, len(items))
	itsm := lo.GroupBy(items, func(item *macro.Item) int64 {
		return model.GetCP(item).CI.QuestionID
	})
	for k, its := range itsm {
		if k == 0 || len(its) == 1 {
			res = append(res, its...)
		} else {
			sort.Slice(its, func(i, j int) bool {
				csdi, oki := model.GetItemContext(its[i])
				csdj, okj := model.GetItemContext(its[j])
				if !oki || !okj {
					return false
				}
				return csdi.BidPrice > csdj.BidPrice
			})
			res = append(res, its[0])
		}
	}
	return res, nil
}

func (s *sameQuestionFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

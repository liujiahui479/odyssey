package itemsfilter

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type userClickContentFilter struct{}

func NewUserClickContentFilter() *userClickContentFilter {
	return &userClickContentFilter{}
}

func (b *userClickContentFilter) Prepare() error { return nil }
func (b *userClickContentFilter) Destroy() error { return nil }

func (b *userClickContentFilter) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	if user.MemberID() == 0 {
		return items, nil
	}
	res := make(macro.ItemList, 0, len(items))
	u, ok := model.GetUser(user)
	contents := map[string]struct{}{}
	if ok && u.ClickContent != nil {
		contents = u.ClickContent
	}
	for _, item := range items {
		if recallType := item.RecallType()[0]; recallType != macro.RecallType_Bid {
			res = append(res, item)
		} else {
			if _, ok := contents[strings.Join([]string{strconv.FormatInt(item.ContentID(), 10), contentTypeValue(item.ContentType())}, ":")]; ok {
				res = append(res, item)
			}
		}
	}
	return res, nil
}

func (b *userClickContentFilter) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

func contentTypeValue(contentType macro.ContentType) string {
	switch contentType {
	case macro.ContentType_ANSWER:
		return "1"
	case macro.ContentType_POST:
		return "2"
	case macro.ContentType_QUESTION:
		return "3"
	case macro.ContentType_ZVIDEO:
		return "4"
	}
	return ""
}

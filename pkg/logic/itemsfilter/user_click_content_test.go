package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func TestUserClickContentFilter_Process(t *testing.T) {

	filter := NewUserClickContentFilter()

	env := &macro.Env{}
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{
			ID: 1309,
		},
	})
	loginUser := macro.UserBuilder().WithMemberID(1).Build()
	user := macro.UserBuilder().Build()
	items := macro.ItemList{}

	item1 := macro.ItemBuilder().WithContentType(1).WithContentID(1234).WithRecallType([]macro.RecallType{macro.RecallType_ALS}).Build()
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithContentType(1).WithContentID(5678).WithRecallType([]macro.RecallType{macro.RecallType_Bid}).Build()
	items = append(items, item2)

	item3 := macro.ItemBuilder().WithContentType(1).WithContentID(9101112).WithRecallType([]macro.RecallType{macro.RecallType_Bid}).Build()
	items = append(items, item3)

	filteredItems, _ := filter.Process(env, ctx, user, items)
	assert.Equal(t, len(filteredItems), 3)

	filteredItems, _ = filter.Process(env, ctx, loginUser, items)
	assert.Equal(t, len(filteredItems), 1)

	zlUser := &model.User{
		ClickContent: map[string]struct{}{
			"9101112:1": {},
		},
	}
	model.SetUser(loginUser, zlUser)
	filteredItems, _ = filter.Process(env, ctx, loginUser, items)
	assert.Equal(t, len(filteredItems), 2)
}

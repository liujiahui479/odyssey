package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func TestUserPluginFilter_Process(t *testing.T) {
	env := &macro.Env{}
	ctx := &macro.Context{}
	user := &macro.User{}
	loginUser := macro.UserBuilder().WithMemberID(1).Build()
	items := macro.ItemList{}

	filter := NewUserPluginFilter()

	item1 := macro.ItemBuilder().WithContentType(1).WithContentID(111).WithRecallType([]macro.RecallType{macro.RecallType_ALS}).Build()
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithContentType(1).WithContentID(222).WithRecallType([]macro.RecallType{macro.RecallType_Bid}).Build()
	items = append(items, item2)

	item3 := macro.ItemBuilder().WithContentType(1).WithContentID(333).WithRecallType([]macro.RecallType{macro.RecallType_Bid}).Build()
	model.SetItemContext(item3, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			PluginIDs: []string{"1", "2"},
		},
	})
	items = append(items, item3)

	filteredItems, _ := filter.Process(env, ctx, user, items)
	assert.Equal(t, len(filteredItems), 3)

	filteredItems, _ = filter.Process(env, ctx, loginUser, items)
	assert.Equal(t, len(filteredItems), 3)

	zlUser := &model.User{
		ClickPlugin: map[string]struct{}{
			"1": {},
			"2": {},
			"3": {},
			"5": {},
		},
		ConvPlugin: map[string]struct{}{
			"1": {},
			"2": {},
		},
	}
	item4 := macro.ItemBuilder().WithContentType(1).WithContentID(444).WithRecallType([]macro.RecallType{macro.RecallType_Bid}).Build()
	model.SetItemContext(item4, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			PluginIDs: []string{"1", "2", "3", "4", "5"},
		},
	})
	items = append(items, item4)
	model.SetUser(loginUser, zlUser)
	filteredItems, _ = filter.Process(env, ctx, loginUser, items)
	assert.Equal(t, len(filteredItems), 3)
	itx, _ := model.GetItemContext(filteredItems[2])
	assert.Equal(t, len(itx.CreativeMeta.PluginIDs), 2)

	item5 := macro.ItemBuilder().WithContentType(1).WithContentID(444).WithRecallType([]macro.RecallType{macro.RecallType_Bid}).Build()
	model.SetItemContext(item5, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			PluginIDs: []string{"4", "6", "8", "10"},
		},
	})
	items = append(items, item5)
	filteredItems, _ = filter.Process(env, ctx, loginUser, items)
	assert.Equal(t, len(filteredItems), 4)
	itx, _ = model.GetItemContext(filteredItems[3])
	assert.Equal(t, len(itx.CreativeMeta.PluginIDs), 4)
}

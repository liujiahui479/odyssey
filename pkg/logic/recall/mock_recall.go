package recall

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
)

type mockRecaller struct{}

func NewMockRecaller() *mockRecaller {
	return &mockRecaller{}
}

func (m *mockRecaller) Prepare() error { return nil }
func (m *mockRecaller) Destroy() error { return nil }

func (m *mockRecaller) Process(_ *macro.Env, ctx *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_Bid, MockItems(), nil
}

func (m *mockRecaller) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_Bid, macro.ItemList{}, nil
}

func MockItems() macro.ItemList {
	mockContents := []string{"661255783:1", "242186845:2"}
	res := make([]*macro.Item, 0, len(mockContents))
	for _, content := range mockContents {
		parts := strings.Split(content, ":")
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		t, _ := strconv.ParseInt(parts[1], 10, 64)
		res = append(res, macro.ItemBuilder().WithContentID(id).WithContentType(macro.ContentType(t)).WithScore(0.0).WithContentUnit(&macro.ContentUnit{
			ContentID:   id,
			ContentType: macro.ContentType(t),
		}).Build())
	}
	return res
}

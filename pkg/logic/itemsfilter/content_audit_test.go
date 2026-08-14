package itemsfilter

import (
	"context"
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type fakeKV struct {
	db.KV[int64, map[string]bool]
	kmap map[int64]map[string]bool
}

func NewFakeKV() *fakeKV {
	return &fakeKV{
		kmap: map[int64]map[string]bool{1400: {
			"1:1234": true,
			"2:2345": true,
		}},
	}
}

func (f *fakeKV) Get(ctx context.Context, id int64) (map[string]bool, error) {
	return f.kmap[id], nil
}

type ContentAuditFilterTestSuite struct {
	suite.Suite
	p *contentAuditFilter
}

func TestContentAuditFilterTestSuite(t *testing.T) {
	suite.Run(t, new(ContentAuditFilterTestSuite))
}

func (t *ContentAuditFilterTestSuite) SetupTest() {
	t.p = NewContentAuditFilter(NewFakeKV())
}

func (t *ContentAuditFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().WithContentType(1).WithContentID(1234).Build()
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithContentType(1).WithContentID(9).Build()
	items = append(items, item2)
	ctx := macro.ContextBuilder().Build()
	zlCtx := &model.Context{
		Channel: &model.Channel{ID: 1400},
	}
	model.SetContext(ctx, zlCtx)
	env := macro.EnvBuilder().WithCtx(context.Background()).Build()
	res, err := t.p.Process(env, ctx, nil, items)
	assert.Equal(t.T(), err, nil)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), 9, int(res[0].ContentID()))
}

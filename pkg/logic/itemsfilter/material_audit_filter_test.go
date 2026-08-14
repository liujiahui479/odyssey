package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func Test_materialAuditFilter_Process(t *testing.T) {
	filter := NewMaterialAuditFilter()
	items := make(macro.ItemList, 0)
	item0 := macro.ItemBuilder().Build()
	model.SetItemContext(item0, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			Materials: nil,
		},
	})
	items = append(items, item0)
	item1 := macro.ItemBuilder().Build()
	model.SetItemContext(item1, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			Materials: &[]*model.Material{},
		},
	})
	items = append(items, item1)
	item2 := macro.ItemBuilder().Build()
	model.SetItemContext(item2, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			Materials: &[]*model.Material{{}},
		},
	})
	items = append(items, item2)

	ctx1 := macro.ContextBuilder().Build()
	model.SetContext(ctx1, &model.Context{
		Request: &odypb.GetPromotionContentsRequest{
			Transmission: &odypb.Transmission{
				ZocaTransmission: &odypb.ZocaTransmission{
					ExtraInfo: map[string]string{
						"need_push_material": "0",
					},
				},
			},
		},
	})
	res, _ := filter.Process(nil, ctx1, nil, items)
	assert.Equal(t, 3, len(res))

	ctx2 := macro.ContextBuilder().Build()
	model.SetContext(ctx2, &model.Context{
		Request: &odypb.GetPromotionContentsRequest{
			Transmission: &odypb.Transmission{
				ZocaTransmission: &odypb.ZocaTransmission{
					ExtraInfo: map[string]string{
						"need_push_material": "1",
					},
				},
			},
		},
	})
	res2, _ := filter.Process(nil, ctx2, nil, items)
	assert.Equal(t, 1, len(res2))
}

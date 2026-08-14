package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/advertiserchannellimitdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func TestChannelLimitFilter_Process(t *testing.T) {
	db := &advertiserchannellimitdb.DB{}
	require.NoError(t, db.Update(`[{"1":[1234,1345]},{"2":[1357]}]`))

	filter := NewChannelLimitFilter(db)
	ctx := macro.ContextBuilder().Build()
	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{ID: 1234},
	})

	item1 := macro.ItemBuilder().WithCreativeID(1).Build()
	item1.SetCps(&model.CP{PI: &model.PromotionInfo{AdvertiserID: 1}})
	item2 := macro.ItemBuilder().WithCreativeID(2).Build()
	item2.SetCps(&model.CP{PI: &model.PromotionInfo{AdvertiserID: 2}})
	item3 := macro.ItemBuilder().WithCreativeID(3).Build()
	item3.SetCps(&model.CP{PI: &model.PromotionInfo{AdvertiserID: 3}})

	res, err := filter.Process(nil, ctx, nil, macro.ItemList{item1, item2, item3})
	require.NoError(t, err)
	require.Len(t, res, 2)
	assert.Equal(t, int64(1), res[0].CreativeID())
	assert.Equal(t, int64(3), res[1].CreativeID())

	model.SetContext(ctx, &model.Context{
		Channel: &model.Channel{ID: 1357},
	})
	res, err = filter.Process(nil, ctx, nil, macro.ItemList{item1, item2, item3})
	require.NoError(t, err)
	require.Len(t, res, 2)
	assert.Equal(t, int64(2), res[0].CreativeID())
	assert.Equal(t, int64(3), res[1].CreativeID())
}

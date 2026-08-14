package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type CtrThresholdFilterTestSuite struct {
	suite.Suite
	p *ctrThreshold
}

func TestCtrThresholdFilterTestSuite(t *testing.T) {
	suite.Run(t, new(CtrThresholdFilterTestSuite))
}

func (t *CtrThresholdFilterTestSuite) SetupTest() {
	t.p = NewCtrThreshold(map[string]float64{
		"137502": 0.5,
		"1250":   0.2,
	})
}

func (t *CtrThresholdFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().WithContentID(2).Build()
	model.SetItemContext(item1, &model.ItemContext{
		PredictCTR: 0.6,
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithContentID(9).Build()
	model.SetItemContext(item2, &model.ItemContext{
		PredictCTR: 0.3,
	})
	items = append(items, item2)
	ctx := macro.ContextBuilder().Build()
	zlCtx := &model.Context{
		Channel: &model.Channel{ID: 1375, PosID: "02"},
	}
	model.SetContext(ctx, zlCtx)
	res, err := t.p.Process(nil, ctx, nil, items)
	assert.Equal(t.T(), err, nil)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), 2, int(res[0].ContentID()))
}

func (t *CtrThresholdFilterTestSuite) TestTryGetThreshold() {
	channelID := "1375"
	posID := "02"
	assert.Equal(t.T(), 0.5, t.p.tryGetThreshold(channelID, posID))

	channelID = "1375"
	posID = "137502"
	assert.Equal(t.T(), 0.5, t.p.tryGetThreshold(channelID, posID))

	channelID = "1375"
	posID = "01"
	assert.Equal(t.T(), -1.0, t.p.tryGetThreshold(channelID, posID))

	channelID = "1250"
	posID = "01"
	assert.Equal(t.T(), 0.2, t.p.tryGetThreshold(channelID, posID))
}

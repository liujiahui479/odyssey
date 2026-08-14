package itemsfilter

import (
	"math"
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type PluginClickFilterTestSuite struct {
	suite.Suite
	p *pluginClick
}

func TestPluginClickFilterTestSuite(t *testing.T) {
	suite.Run(t, new(PluginClickFilterTestSuite))
}

func (t *PluginClickFilterTestSuite) SetupTest() {
	t.p = NewPluginClick(map[int64]int64{
		13: 1,
		19: 2,
		2:  0,
		3:  0,
		4:  0,
		5:  0,
		8:  2,
		9:  1,
	})
}

func (t *PluginClickFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().WithContentID(2).Build()
	model.SetItemContext(item1, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			RealTimeStats: map[string]string{
				"zm_plugin_click":  "1000",
				"zhi_plugin_click": "5",
			},
		},
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithContentID(9).Build()
	model.SetItemContext(item2, &model.ItemContext{
		CreativeMeta: &model.CreativeMeta{
			RealTimeStats: map[string]string{
				"zm_plugin_click":  "5",
				"zhi_plugin_click": "10",
			},
		},
	})
	items = append(items, item2)

	res, _ := t.p.Process(nil, nil, nil, items)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), 2, int(res[0].ContentID()))
}

func (t *PluginClickFilterTestSuite) TestGetThreshold() {
	assert.Less(t.T(), math.Abs(math.MaxFloat64-t.p.getThreshold(2)), 0.000000000001)
	assert.Less(t.T(), math.Abs(math.MaxFloat64-t.p.getThreshold(24)), 0.000000000001)
	assert.Equal(t.T(), t.p.getThreshold(39), 0.8)
	assert.Equal(t.T(), t.p.getThreshold(29), 0.4)
}

func (t *PluginClickFilterTestSuite) TestGetPluginClickRate() {
	r := map[string]string{
		"zm_plugin_click": "1",
	}

	assert.Equal(t.T(), 0.0, t.p.getPluginClickRate(r))

	r = map[string]string{
		"zm_plugin_click": "a",
	}
	assert.Equal(t.T(), 0.0, t.p.getPluginClickRate(r))

	r = map[string]string{
		"zm_plugin_click":  "1",
		"zhi_plugin_click": "0",
	}
	assert.Equal(t.T(), 0.0, t.p.getPluginClickRate(r))

	r = map[string]string{
		"zm_plugin_click":  "1",
		"zhi_plugin_click": "5",
	}
	assert.Equal(t.T(), 0.2, t.p.getPluginClickRate(r))

	r = map[string]string{
		"zm_plugin_click":  "10",
		"zhi_plugin_click": "5",
	}
	assert.Equal(t.T(), 2.0, t.p.getPluginClickRate(r))
}

package itemsfilter

import (
	"testing"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type AgentFilterTestSuite struct {
	suite.Suite
	u *agent
}

func TestAgentFilterTestSuite(t *testing.T) {
	suite.Run(t, new(AgentFilterTestSuite))
}

func (t *AgentFilterTestSuite) SetupTest() {
	t.u, _ = NewAgent()
}

func (t *AgentFilterTestSuite) TestProcess() {
	var items macro.ItemList
	item1 := macro.ItemBuilder().WithCreativeID(1).Build()
	item1.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 1,
		},
		PI: &model.PromotionInfo{
			AgentID: 1,
		},
	})
	items = append(items, item1)

	item2 := macro.ItemBuilder().WithCreativeID(12).Build()
	item2.SetCps(&model.CP{
		CI: &model.CreativeInfo{
			CreativeID: 12,
		},
		PI: &model.PromotionInfo{
			AgentID: 12,
		},
	})
	items = append(items, item2)

	res, _ := t.u.Process(nil, nil, nil, items)
	assert.Len(t.T(), res, 1)
	assert.Equal(t.T(), res[0].CreativeID(), int64(1))
}

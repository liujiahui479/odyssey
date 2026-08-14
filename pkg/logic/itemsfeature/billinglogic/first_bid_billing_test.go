package billinglogic

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

func Test_firstBidBilling_Process(t *testing.T) {
	billing := firstBidBillng{searchOCPXMinBidPrice: 35.0}
	items := buildItems()
	_ = billing.Process(nil, nil, nil, items)
	item0, _ := model.GetItemContext(items[0])
	item1, _ := model.GetItemContext(items[1])
	item2, _ := model.GetItemContext(items[2])
	item3, _ := model.GetItemContext(items[3])
	item4, _ := model.GetItemContext(items[4])
	item5, _ := model.GetItemContext(items[5])
	assert.Equal(t, item0.Cost, float64(84))
	assert.Equal(t, item1.Cost, float64(49))
	assert.Equal(t, item2.Cost, float64(47))
	assert.Equal(t, item3.Cost, float64(39))
	assert.Equal(t, item4.Cost, float64(35))
	assert.Equal(t, item5.Cost, float64(35))
}

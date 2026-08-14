package itemsdb

import (
	"context"
	"fmt"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/alicebob/miniredis"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

type LowBudgetTestSuite struct {
	suite.Suite
	ikv       *RLowBudget
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
}

func TestLowBudgetTestSuite(t *testing.T) {
	suite.Run(t, new(LowBudgetTestSuite))
}

func (t *LowBudgetTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()
	wl := &RWhitelist{
		&Inverted{
			Rdb: t.mockRedis,
			Opt: options.KV{
				Interval: 1 * time.Minute,
			},
			Data: map[string]macro.ItemList{},
		},
	}
	_ = wl.Reload(context.Background())

	t.ikv = &RLowBudget{
		&Inverted{
			Rdb: t.mockRedis,
			Opt: options.KV{
				Interval: 1 * time.Minute,
			},
			Data: map[string]macro.ItemList{},
		},
		[]db.KV[string, macro.ItemList]{wl},
	}
}

func (t *LowBudgetTestSuite) LoadData() {
	now := time.Now()
	todayDate := now.Format(dateFormat)
	ctx := context.Background()

	freeData := make([]string, 0, 20)
	for i := 0; i < 20; i++ {
		freeData = append(freeData, fmt.Sprintf("%d:%d", i, i))
	}
	costData := make([]string, 0, 30)
	for i := 0; i < 30; i++ {
		costData = append(costData, fmt.Sprintf("%d:%d", i, i))
	}
	t.mockRedis.SAdd(ctx, redisKeyLowBudgetFreePrefix+todayDate, freeData)
	t.mockRedis.SAdd(ctx, redisKeyLowBudgetCostPrefix+todayDate, costData)

	tags := map[int]string{
		10: "1008",
		12: "100801",
		5:  "1",
	}

	for count, tag := range tags {
		data := make([]string, 0, count)
		for i := 0; i < count; i++ {
			data = append(data, fmt.Sprintf("100%d:100%d", i, i))
		}
		if tag == "1" {
			data = append(data, "0:0")
		}
		t.mockRedis.SAdd(ctx, redisKeyPriorTags, tag)
		t.mockRedis.SAdd(ctx, redisPriorWhiteListTagPrefix+tag, data)
	}
}

func (t *LowBudgetTestSuite) TestLoadLBContents() {
	ctx := context.Background()
	now := time.Now()
	todayDate := now.Format(dateFormat)
	result, _ := t.ikv.loadContents(ctx)
	assert.Len(t.T(), result[redisKeyLowBudgetFreePrefix+todayDate], 20)
	assert.Len(t.T(), result[redisKeyLowBudgetCostPrefix+todayDate], 30)
}

func (t *LowBudgetTestSuite) TestReload() {
	ctx := context.Background()
	_ = t.ikv.Reload(ctx)
	now := time.Now()
	todayDate := now.Format(dateFormat)
	assert.Len(t.T(), t.ikv.Data[redisKeyLowBudgetFreePrefix+todayDate], 19)
	assert.Len(t.T(), t.ikv.Data[redisKeyLowBudgetCostPrefix+todayDate], 29)
}

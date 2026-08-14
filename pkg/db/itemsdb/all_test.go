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

type AllTestSuite struct {
	suite.Suite
	ikv       *RAll
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
}

func TestAllTestSuite(t *testing.T) {
	suite.Run(t, new(AllTestSuite))
}

func (t *AllTestSuite) SetupTest() {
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

	t.ikv = &RAll{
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

func (t *AllTestSuite) LoadData() {
	now := time.Now()
	todayDate := now.Format(dateFormat)
	ctx := context.Background()

	data := make([]string, 0, 10)
	for i := 0; i < 10; i++ {
		data = append(data, fmt.Sprintf("%d:%d", i, i))
	}
	t.mockRedis.SAdd(ctx, redisKeyAllPrefix+todayDate, data)
	tomorrowDate := now.AddDate(0, 0, 1).Format(dateFormat)
	t.mockRedis.SAdd(ctx, redisKeyAllPrefix+tomorrowDate, data[0:5])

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

func (t *AllTestSuite) TestGetContentByDate() {
	now := time.Now()
	todayDate := now.Format(dateFormat)
	tomorrowDate := now.AddDate(0, 0, 1).Format(dateFormat)
	ctx := context.Background()
	result, err := t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisKeyAllPrefix+todayDate)
	assert.Nil(t.T(), err)
	assert.Len(t.T(), result, 10)
	assert.Equal(t.T(), result[0].ContentID(), int64(0))
	assert.Equal(t.T(), result[0].ContentType(), macro.ContentType(0))

	result, _ = t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisKeyAllPrefix+tomorrowDate)
	assert.Len(t.T(), result, 5)
	assert.Equal(t.T(), result[3].ContentID(), int64(3))
	assert.Equal(t.T(), result[3].ContentType(), macro.ContentType(3))

	result, _ = t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisKeyLowBudgetFreePrefix+todayDate)
	assert.Len(t.T(), result, 20)
	assert.Equal(t.T(), int64(9), result[19].ContentID())
	result, _ = t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisKeyLowBudgetCostPrefix+todayDate)
	assert.Len(t.T(), result, 30)
	assert.Equal(t.T(), int64(9), result[29].ContentID())

	result, _ = t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisPriorWhiteListTagPrefix+"1008")
	assert.Len(t.T(), result, 10)
	assert.Equal(t.T(), int64(1004), result[4].ContentID())
	result, _ = t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisPriorWhiteListTagPrefix+"100801")
	assert.Len(t.T(), result, 12)
	result, _ = t.ikv.GetContentByDate(ctx, t.ikv.Rdb, redisPriorWhiteListTagPrefix+"1")
	assert.Len(t.T(), result, 6)
	assert.Equal(t.T(), int64(1003), result[4].ContentID())
}

func (t *AllTestSuite) TestLoadAllContents() {
	ctx := context.Background()
	now := time.Now()
	todayDate := now.Format(dateFormat)
	tomorrowDate := now.AddDate(0, 0, 1).Format(dateFormat)
	result, _ := t.ikv.loadContents(ctx)
	assert.Len(t.T(), result[todayDate], 10)
	assert.Len(t.T(), result[tomorrowDate], 5)
}

func (t *AllTestSuite) TestReload() {
	ctx := context.Background()
	_ = t.ikv.Reload(ctx)
	now := time.Now()
	todayDate := now.Format(dateFormat)
	tomorrowDate := now.AddDate(0, 0, 1).Format(dateFormat)
	assert.Len(t.T(), t.ikv.Data[todayDate], 9)
	assert.Len(t.T(), t.ikv.Data[tomorrowDate], 4)
}

func (t *AllTestSuite) TestClear() {
	src := map[string]macro.ItemList{
		"222": {
			macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
				ContentID:   1,
				ContentType: 1,
			}).Build(),
			macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
				ContentID:   5,
				ContentType: 5,
			}).Build(),
		},
		"333": {
			macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
				ContentID:   1,
				ContentType: 1,
			}).Build(),
			macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
				ContentID:   6,
				ContentType: 6,
			}).Build(),
		},
		"444": {
			macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
				ContentID:   2,
				ContentType: 2,
			}).Build(),
		},
	}
	whitelist := macro.ItemList{
		macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
			ContentID:   1,
			ContentType: 1,
		}).Build(),
		macro.ItemBuilder().WithContentUnit(&macro.ContentUnit{
			ContentID:   5,
			ContentType: 5,
		}).Build(),
	}
	clear(src, whitelist)
	assert.Len(t.T(), src["222"], 0)
	assert.Len(t.T(), src["333"], 1)
	assert.Len(t.T(), src["444"], 1)
}

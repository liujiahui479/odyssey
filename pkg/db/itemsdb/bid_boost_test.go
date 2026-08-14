package itemsdb

import (
	"context"
	"fmt"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/alicebob/miniredis"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

type BidBoostTestSuite struct {
	suite.Suite
	ikv       *RBidBoost
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
}

func TestBidBoostTestSuite(t *testing.T) {
	suite.Run(t, new(BidBoostTestSuite))
}

func (t *BidBoostTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()

	t.ikv = &RBidBoost{
		&Inverted{
			Rdb: t.mockRedis,
			Opt: options.KV{
				Interval: 1 * time.Minute,
			},
			Data: map[string]macro.ItemList{},
		},
	}
}

func (t *BidBoostTestSuite) LoadData() {
	ctx := context.Background()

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

		t.mockRedis.SAdd(ctx, redisKeyBidBoostTags, tag)
		t.mockRedis.SAdd(ctx, redisBidBoostTagPrefix+tag, data)
	}
}

func (t *BidBoostTestSuite) TestLoadAllTags() {
	ctx := context.Background()
	result, _ := t.ikv.allTags(ctx)
	assert.Len(t.T(), result, 3)
	assert.Contains(t.T(), result, "1008")
	assert.Contains(t.T(), result, "100801")
	assert.Contains(t.T(), result, "1")
}

func (t *BidBoostTestSuite) TestLoadBidBoostContents() {
	ctx := context.Background()
	result, _ := t.ikv.loadContents(ctx)
	assert.Len(t.T(), result["1008"], 10)
	assert.Len(t.T(), result["100801"], 12)
	assert.Len(t.T(), result["1"], 5)
}

func (t *BidBoostTestSuite) TestReload() {
	ctx := context.Background()
	_ = t.ikv.Reload(ctx)
	assert.Len(t.T(), t.ikv.Data["1008"], 10)
	assert.Len(t.T(), t.ikv.Data["100801"], 12)
	assert.Len(t.T(), t.ikv.Data["1"], 5)
}

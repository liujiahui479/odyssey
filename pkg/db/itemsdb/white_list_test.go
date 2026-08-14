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

type WhitelistTestSuite struct {
	suite.Suite
	ikv       *RWhitelist
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
}

func TestWhitelistTestSuite(t *testing.T) {
	suite.Run(t, new(WhitelistTestSuite))
}

func (t *WhitelistTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()

	t.ikv = &RWhitelist{
		&Inverted{
			Rdb: t.mockRedis,
			Opt: options.KV{
				Interval: 1 * time.Minute,
			},
			Data: map[string]macro.ItemList{},
		},
	}
}

func (t *WhitelistTestSuite) LoadData() {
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

		t.mockRedis.SAdd(ctx, redisKeyPriorTags, tag)
		t.mockRedis.SAdd(ctx, redisPriorWhiteListTagPrefix+tag, data)
	}
}

func (t *WhitelistTestSuite) TestLoadAllTags() {
	ctx := context.Background()
	result, _ := t.ikv.allTags(ctx)
	assert.Len(t.T(), result, 3)
	assert.Contains(t.T(), result, "1008")
	assert.Contains(t.T(), result, "100801")
	assert.Contains(t.T(), result, "1")
}

func (t *WhitelistTestSuite) TestLoadWhitelistContents() {
	ctx := context.Background()
	result, _ := t.ikv.loadContents(ctx)
	assert.Len(t.T(), result["1008"], 10)
	assert.Len(t.T(), result["100801"], 12)
	assert.Len(t.T(), result["1"], 5)
}

func (t *WhitelistTestSuite) TestReload() {
	ctx := context.Background()
	_ = t.ikv.Reload(ctx)
	assert.Len(t.T(), t.ikv.Data["1008"], 10)
	assert.Len(t.T(), t.ikv.Data["100801"], 12)
	assert.Len(t.T(), t.ikv.Data["1"], 5)
}

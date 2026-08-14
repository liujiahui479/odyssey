package recall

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
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/itemsdb"
)

type AllRecallerTestSuite struct {
	suite.Suite
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
	all       *allRecaller
}

func TestAllRecallerTestSuite(t *testing.T) {
	suite.Run(t, new(AllRecallerTestSuite))
}

func (t *AllRecallerTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()

	wl, _ := itemsdb.NewRWhitelist(
		t.mockRedis,
		options.KV{
			Interval: 1 * time.Minute,
		},
	)

	rkv, _ := itemsdb.NewRALL(
		t.mockRedis,
		options.KV{
			Interval: 1 * time.Minute,
		},
		[]db.KV[string, macro.ItemList]{wl},
	)

	t.all, _ = NewAll(rkv)
}

func (t *AllRecallerTestSuite) LoadData() {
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

func (t *AllRecallerTestSuite) TestProcess() {
	env := macro.EnvBuilder().Build()
	x, y, z := t.all.Process(env, nil, nil)
	assert.Nil(t.T(), z)
	assert.Equal(t.T(), macro.RecallType_AllRecall, x)
	assert.Len(t.T(), y, 9)
}

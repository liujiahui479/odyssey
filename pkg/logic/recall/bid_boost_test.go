package recall

import (
	"context"
	"fmt"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"
	"github.com/alicebob/miniredis"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/itemsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type BidBoostRecallerTestSuite struct {
	suite.Suite
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
	wl        *bidBoostRecaller
}

func TestBidBoostRecallerTestSuite(t *testing.T) {
	suite.Run(t, new(BidBoostRecallerTestSuite))
}

func (t *BidBoostRecallerTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()
	rkv, _ := itemsdb.NewRBidBoost(
		t.mockRedis,
		options.KV{
			Interval: 1 * time.Minute,
		},
	)
	t.wl, _ = NewBidBoostRecaller(rkv, "")
}

func (t *BidBoostRecallerTestSuite) LoadData() {
	ctx := context.Background()
	tags := map[int]string{
		10: "1008",
		12: "100801",
		5:  "1",
	}

	for count, tag := range tags {
		data := make([]string, 0, count)
		for i := 0; i < count; i++ {
			data = append(data, fmt.Sprintf("%d:%d", i, i))
		}
		t.mockRedis.SAdd(ctx, redisKeyBidBoostTags, tag)
		t.mockRedis.SAdd(ctx, redisBidBoostTagPrefix+tag, data)
	}
}

func (t *BidBoostRecallerTestSuite) TestProcess() {
	env := macro.EnvBuilder().Build()
	ctx := macro.ContextBuilder().Build()
	param := &odysseus.GetPromotionContentsRequest{
		Transmission: &odysseus.Transmission{
			ZocaTransmission: &odysseus.ZocaTransmission{
				ExtraInfo: map[string]string{
					"bid_boost_recall_tag": "1008",
				},
			},
		},
	}

	model.SetContext(ctx, &model.Context{
		Request: param,
	})

	x, y, z := t.wl.Process(env, ctx, nil)
	assert.Nil(t.T(), z)
	assert.Equal(t.T(), macro.RecallType_Bid, x)
	assert.Len(t.T(), y, 10)

	param.Transmission.ZocaTransmission.ExtraInfo["bid_boost_recall_tag"] = "1,1008"
	_, y, _ = t.wl.Process(env, ctx, nil)
	assert.Len(t.T(), y, 15)
}

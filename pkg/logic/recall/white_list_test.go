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

type WhiteListRecallerTestSuite struct {
	suite.Suite
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
	wl        *whiteListRecaller
}

func TestWhiteListRecallerTestSuite(t *testing.T) {
	suite.Run(t, new(WhiteListRecallerTestSuite))
}

func (t *WhiteListRecallerTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()
	rkv, _ := itemsdb.NewRWhitelist(
		t.mockRedis,
		options.KV{
			Interval: 1 * time.Minute,
		},
	)
	t.wl, _ = NewWhiteListRecaller(rkv)
}

func (t *WhiteListRecallerTestSuite) LoadData() {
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
		t.mockRedis.SAdd(ctx, redisKeyPriorTags, tag)
		t.mockRedis.SAdd(ctx, redisPriorWhiteListTagPrefix+tag, data)
	}
}

func (t *WhiteListRecallerTestSuite) TestProcess() {
	env := macro.EnvBuilder().Build()
	ctx := macro.ContextBuilder().Build()
	param := &odysseus.GetPromotionContentsRequest{
		Transmission: &odysseus.Transmission{
			ZocaTransmission: &odysseus.ZocaTransmission{
				ExtraInfo: map[string]string{
					"channel_id":       "1008",
					"posid":            "100801",
					"prior_recall_tag": "0",
				},
			},
		},
	}

	model.SetContext(ctx, &model.Context{
		Request: param,
	})

	x, y, z := t.wl.Process(env, ctx, nil)
	assert.Nil(t.T(), z)
	assert.Equal(t.T(), macro.RecallType_WhiteList, x)
	assert.Len(t.T(), y, 10)

	param.Transmission.ZocaTransmission.ExtraInfo["posid"] = "01"
	_, y, _ = t.wl.Process(env, ctx, nil)
	assert.Len(t.T(), y, 22)

	param.Transmission.ZocaTransmission.ExtraInfo["prior_recall_tag"] = "1"
	_, y, _ = t.wl.Process(env, ctx, nil)
	assert.Len(t.T(), y, 27)
}

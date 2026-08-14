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

type LBRecallerTestSuite struct {
	suite.Suite
	fakeRedis *miniredis.Miniredis
	mockRedis redis.Cmdable
	lb        *lowBudgetRecaller
}

func TestLBRecallerTestSuite(t *testing.T) {
	suite.Run(t, new(LBRecallerTestSuite))
}

func (t *LBRecallerTestSuite) SetupTest() {
	t.fakeRedis, _ = miniredis.Run()
	t.mockRedis = redis.NewClient(&redis.Options{Addr: t.fakeRedis.Addr()})
	t.LoadData()
	rkv, _ := itemsdb.NewRLowBudget(
		t.mockRedis,
		options.KV{
			Interval: 1 * time.Minute,
		},
		nil,
	)
	t.lb, _ = NewLowBudgetRecaller(-1, rkv)
}

func (t *LBRecallerTestSuite) LoadData() {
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
}

func (t *LBRecallerTestSuite) TestProcess() {
	env := macro.EnvBuilder().Build()
	ctx := macro.ContextBuilder().Build()
	param := &odysseus.GetPromotionContentsRequest{
		Transmission: &odysseus.Transmission{
			ZocaTransmission: &odysseus.ZocaTransmission{
				ExtraInfo: map[string]string{
					"channel_low_budget": "2",
				},
			},
		},
	}
	model.SetContext(ctx, &model.Context{
		Request: param,
	})

	x, y, z := t.lb.Process(env, ctx, nil)
	assert.Nil(t.T(), z)
	assert.Equal(t.T(), macro.RecallType_TagFollow, x)
	assert.Len(t.T(), y, 20)

	param.Transmission.ZocaTransmission.ExtraInfo["channel_low_budget"] = "1"
	x, y, _ = t.lb.Process(env, ctx, nil)
	assert.Equal(t.T(), macro.RecallType_TagFollow, x)
	assert.Len(t.T(), y, 30)

	t.lb.rawSize = 15
	_, y, _ = t.lb.Process(env, ctx, nil)
	assert.Len(t.T(), y, 15)
}

func (t *LBRecallerTestSuite) TestIsCost() {
	assert.True(t.T(), t.lb.isCost("1"))
	assert.False(t.T(), t.lb.isCost("2"))
	assert.False(t.T(), t.lb.isCost("0"))
}

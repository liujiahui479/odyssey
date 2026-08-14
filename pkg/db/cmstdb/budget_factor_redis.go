package cmstdb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic"
)

const defaultBF float64 = 1.0

type budgetFactorRedisKV struct {
	rdb redis.Cmdable
}

func NewBudgetFactorRedisKV(rdb redis.Cmdable) *budgetFactorRedisKV {
	return &budgetFactorRedisKV{rdb: rdb}
}

func budgetFactorRedisKey(key Key) string {
	date := time.Now().Format("20060102")
	if key.CostType == logic.CostTypeCPC {
		return strings.Join([]string{"zlg-cpc-pid-offline:10005", strconv.FormatInt(key.CreativeID, 10), "test", date, "value"}, ":")
	}
	return strings.Join([]string{"zp-pid-offline:10005", strconv.FormatInt(key.CreativeID, 10), "test", date, "value"}, ":")
}

func (s *budgetFactorRedisKV) Get(ctx context.Context, key Key) (float64, error) {
	res, err := s.rdb.Get(ctx, budgetFactorRedisKey(key)).Result()
	if errors.Is(err, redis.Nil) {
		return defaultBF, nil
	}
	if val, err := strconv.ParseFloat(res, 64); err == nil {
		return val, nil
	}

	return defaultBF, nil
}

func (s *budgetFactorRedisKV) Set(context.Context, Key, float64) error {
	return nil
}

func (s *budgetFactorRedisKV) Del(ctx context.Context, key Key) error {
	return nil
}

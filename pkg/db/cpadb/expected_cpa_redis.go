package cpadb

import (
	"context"
	"errors"
	"strconv"

	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewExpectedCPARedis(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func redisKey(creativeID int64) string {
	return "zlg-cre-exp-cpa:" + strconv.FormatInt(creativeID, 10)
}

func (s *redisKV) Get(ctx context.Context, creativeID int64) (int64, error) {
	res, err := s.rdb.Get(ctx, redisKey(creativeID)).Int64()
	if err == nil || errors.Is(err, redis.Nil) {
		return res, nil
	}

	return 0, err
}

func (s *redisKV) Set(context.Context, int64, int64) error { return nil }
func (s *redisKV) Del(context.Context, int64) error        { return nil }

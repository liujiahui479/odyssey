package custdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, custID int64) (float64, error) {
	res, err := s.rdb.HGet(ctx, fmt.Sprintf("zl-cust:%d", custID), "plugin_ctr").Float64()
	if err == nil || errors.Is(err, redis.Nil) {
		return res, nil
	}

	return 0.0, err
}

func (s *redisKV) Set(ctx context.Context, channelID int64, factor float64) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, channelID int64) error {
	return nil
}

package cpadb

import (
	"context"
	"errors"

	"github.com/go-redis/redis/v8"
)

type globalRedisKV struct {
	rdb redis.Cmdable
}

func NewGlobalRedisKV(rdb redis.Cmdable) *globalRedisKV {
	return &globalRedisKV{rdb: rdb}
}

func (s *globalRedisKV) Get(ctx context.Context, globalKey struct{}) (int64, error) {
	res, err := s.rdb.Get(ctx, "zlg-cre-exp-cpa:total").Int64()
	if err == nil || errors.Is(err, redis.Nil) {
		return res, nil
	}

	return 0, err
}

func (s *globalRedisKV) Set(context.Context, struct{}, int64) error { return nil }
func (s *globalRedisKV) Del(context.Context, struct{}) error        { return nil }

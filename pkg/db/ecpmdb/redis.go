package ecpmdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, key int64) (model.ECPMThreshold, error) {
	var res model.ECPMThreshold
	err := s.rdb.HGetAll(ctx, fmt.Sprintf("ecpm:lastday:%d", key)).Scan(&res)
	if err == nil || errors.Is(err, redis.Nil) {
		return res, nil
	}

	return model.ECPMThreshold{}, err
}

func (s *redisKV) Set(ctx context.Context, key int64, v model.ECPMThreshold) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, key int64) error {
	return nil
}

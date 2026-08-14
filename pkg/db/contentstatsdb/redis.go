package contentstatsdb

import (
	"context"
	"errors"

	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, key string) (*model.ContentStats, error) {
	stats := &model.ContentStats{}
	err := s.rdb.HGetAll(ctx, key).Scan(stats)
	if err == nil || errors.Is(err, redis.Nil) {
		return stats, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, key string, v *model.ContentStats) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, key string) error {
	return nil
}

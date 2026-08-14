package pctcvrdb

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

func (s *redisKV) Get(ctx context.Context, key Key) (PCtCvrThreshold, error) {
	var res PCtCvrThreshold
	err := s.rdb.HGetAll(ctx, fmt.Sprintf("pctcvr:%d:lastday:%d", key.CostType, key.ChannelID)).Scan(&res)
	if err == nil || errors.Is(err, redis.Nil) {
		return res, nil
	}

	return PCtCvrThreshold{}, err
}

func (s *redisKV) Set(ctx context.Context, key Key, v PCtCvrThreshold) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, key Key) error {
	return nil
}

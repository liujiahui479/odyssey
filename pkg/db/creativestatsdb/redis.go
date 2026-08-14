package creativestatsdb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func redisKey(creativeID int64) string {
	date := time.Now().Format("20060102")
	return strings.Join([]string{"ad-zhimeng-creatine", date, strconv.FormatInt(creativeID, 10)}, ":")
}

func (s *redisKV) Get(ctx context.Context, creativeID int64) (map[string]string, error) {
	res, err := s.rdb.HGetAll(ctx, redisKey(creativeID)).Result()
	if err == nil {
		return res, nil
	}
	if errors.Is(err, redis.Nil) {
		return map[string]string{}, nil
	}
	return nil, err
}

func (s *redisKV) Set(context.Context, int64, map[string]string) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, creativeID int64) error {
	return nil
}

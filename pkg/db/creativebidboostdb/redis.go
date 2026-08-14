package creativebidboostdb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func redisKey(creativeID int64) string {
	return strings.Join([]string{"zp-cre-bid-boost", strconv.FormatInt(creativeID, 10)}, ":")
}

func (s *redisKV) Get(ctx context.Context, creativeID int64) (float64, error) {
	res, err := s.rdb.Get(ctx, redisKey(creativeID)).Result()
	if err == nil {
		val, err := strconv.ParseFloat(res, 64)
		if err == nil {
			return val, nil
		}
		return 0.0, nil
	}
	if errors.Is(err, redis.Nil) {
		return 0.0, nil
	}
	return 0.0, err
}

func (s *redisKV) Set(context.Context, int64, float64) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, creativeID int64) error {
	return nil
}

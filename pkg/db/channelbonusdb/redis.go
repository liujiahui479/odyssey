package channelbonusdb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	rdb redis.Cmdable

	ratio string
	gamma string
}

// Deprecated: 应业务方要求下线功能，保利润率，当前不做功于插件成本.
func NewRedisKV(rdb redis.Cmdable, ratio, gamma string) *redisKV {
	return &redisKV{rdb: rdb, ratio: ratio, gamma: gamma}
}

func redisKey(channelID int64, ratio, gamma string) string {
	return strings.Join([]string{"zl-bonus", strconv.FormatInt(channelID, 10), ratio, gamma}, ":")
}

func (s *redisKV) Get(ctx context.Context, channelID int64) (float64, error) {
	res, err := s.rdb.Get(ctx, redisKey(channelID, s.ratio, s.gamma)).Float64()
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

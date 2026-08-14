package materialstatsdb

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

func redisKey(creativeID, channelID int64) string {
	return strings.Join([]string{
		"zlg-m-act",
		strconv.FormatInt(creativeID, 10),
		strconv.FormatInt(channelID, 10),
	}, ":")
}

func (s *redisKV) Get(ctx context.Context, k Key) (map[string]string, error) {
	res, err := s.rdb.HGetAll(ctx, redisKey(k.CreativeID, k.ChannelID)).Result()
	if err == nil {
		return res, nil
	}

	if errors.Is(err, redis.Nil) {
		return map[string]string{}, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, k Key, v map[string]string) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, k Key) error {
	return nil
}

package cmstdb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

type creativeStatsRedisKV struct {
	rdb redis.Cmdable
}

func NewCreativeStatsRedisKV(rdb redis.Cmdable) *creativeStatsRedisKV {
	return &creativeStatsRedisKV{rdb: rdb}
}

func creativeStatsRedisKey(key Key) string {
	date := time.Now().Format("20060102")
	return strings.Join([]string{"ad-zplus:ad-creative", date, key.ZoneID, strconv.FormatInt(key.CreativeID, 10), strconv.Itoa(int(key.CostType)), key.ProductType}, ":")
}

func (s *creativeStatsRedisKV) Get(ctx context.Context, key Key) (map[string]string, error) {
	res, err := s.rdb.HGetAll(ctx, creativeStatsRedisKey(key)).Result()
	if err == nil {
		return res, nil
	}
	if errors.Is(err, redis.Nil) {
		return map[string]string{}, nil
	}
	return nil, err
}

func (s *creativeStatsRedisKV) Set(context.Context, Key, map[string]string) error {
	return nil
}

func (s *creativeStatsRedisKV) Del(ctx context.Context, key Key) error {
	return nil
}

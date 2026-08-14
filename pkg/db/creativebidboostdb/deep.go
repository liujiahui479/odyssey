package creativebidboostdb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type deepKV struct {
	rdb redis.Cmdable
}

func NewDeepKV(rdb redis.Cmdable) *deepKV {
	return &deepKV{rdb: rdb}
}

func creativeKey(creativeID int64) string {
	return strings.Join([]string{"zp-deep-cre", strconv.FormatInt(creativeID, 10)}, ":")
}

func (s *deepKV) Get(ctx context.Context, creativeID int64) (float64, error) {
	res, err := s.rdb.Get(ctx, creativeKey(creativeID)).Result()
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
	return 0.0, nil
}

func (s *deepKV) Set(context.Context, int64, float64) error {
	return nil
}

func (s *deepKV) Del(ctx context.Context, creativeID int64) error {
	return nil
}

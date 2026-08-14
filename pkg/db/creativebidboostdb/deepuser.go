package creativebidboostdb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type Key struct {
	CreativeID int64
	MemberID   int64
}

type deepUserKV struct {
	rdb redis.Cmdable
}

func NewDeepUserKV(rdb redis.Cmdable) *deepUserKV {
	return &deepUserKV{rdb: rdb}
}

func creativeUserKey(creativeID, memberID int64) string {
	return strings.Join([]string{"zp-deep-cre-u", strconv.FormatInt(creativeID, 10), strconv.FormatInt(memberID, 10)}, ":")
}

func (s *deepUserKV) Get(ctx context.Context, key Key) (float64, error) {
	res, err := s.rdb.Get(ctx, creativeUserKey(key.CreativeID, key.MemberID)).Result()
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

func (s *deepUserKV) Set(context.Context, Key, float64) error {
	return nil
}

func (s *deepUserKV) Del(ctx context.Context, key Key) error {
	return nil
}

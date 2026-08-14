package featuresetdb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/go-redis/redis/v8"
	"github.com/gogo/protobuf/proto"
)

type redisKV struct {
	rdb redis.Cmdable

	ttl time.Duration
}

func NewRedisKV(rdb redis.Cmdable, ttl time.Duration) *redisKV {
	return &redisKV{
		rdb: rdb,
		ttl: ttl,
	}
}

func (s *redisKV) Get(ctx context.Context, k Key) (*feature.FeatureSet, error) {
	return nil, errors.New("not implemented")
}

func (s *redisKV) Set(ctx context.Context, k Key, v *feature.FeatureSet) error {
	bytes, err := proto.Marshal(v)
	if err != nil {
		return err
	}
	return s.rdb.SetEX(ctx, redisKey(k), bytes, s.ttl).Err()
}

func (s *redisKV) Del(ctx context.Context, k Key) error { return nil }

func redisKey(k Key) string {
	return strings.Join([]string{
		"log",
		k.RequestID,
		formatContentType(k.Content.Type),
		strconv.FormatInt(k.Content.ID, 10),
	}, ":")
}

func formatContentType(typ macro.ContentType) string {
	switch typ {
	case macro.ContentType_QUESTION:
		return "Question"
	case macro.ContentType_ANSWER:
		return "Answer"
	case macro.ContentType_POST:
		return "Article"
	case macro.ContentType_ZVIDEO:
		return "ZVideo"
	}
	return "Unknown"
}

package contentactiondb

import (
	"context"
	"errors"
	"fmt"

	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/go-redis/redis/v8"
	"github.com/gogo/protobuf/proto"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, key string) (*fSC.ActionStats, error) {
	b, err := s.rdb.Get(ctx, fmt.Sprintf("zl-ct-as:%s", key)).Bytes()
	if err == nil {
		var v fSC.ActionStats
		err = proto.UnmarshalMerge(b, &v)
		return &v, err
	}

	if errors.Is(err, redis.Nil) {
		return &fSC.ActionStats{}, nil
	}

	return &fSC.ActionStats{}, err
}

func (s *redisKV) Set(ctx context.Context, key string, val *fSC.ActionStats) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, key string) error {
	return nil
}

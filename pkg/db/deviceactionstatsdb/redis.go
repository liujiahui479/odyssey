package deviceactionstatsdb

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

func (s *redisKV) Get(ctx context.Context, k string) (*fSC.ActionStats, error) {
	res, err := s.rdb.Get(ctx, fmt.Sprintf("zl-hill-as:%s", k)).Bytes()
	if err == nil {
		pb := &fSC.ActionStats{}
		err = proto.UnmarshalMerge(res, pb)
		return pb, err
	}

	if errors.Is(err, redis.Nil) {
		return &fSC.ActionStats{}, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, k string, v *fSC.ActionStats) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, k string) error {
	return nil
}

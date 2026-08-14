package userspamactionstatsdb

import (
	"context"
	"errors"
	"fmt"

	fSU "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
	"github.com/go-redis/redis/v8"
	"github.com/gogo/protobuf/proto"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, k int64) (*fSU.SpamActionStats, error) {
	res, err := s.rdb.Get(ctx, fmt.Sprintf("zl-u-spam:%d", k)).Bytes()
	if err == nil {
		pb := &fSU.SpamActionStats{}
		err = proto.UnmarshalMerge(res, pb)
		return pb, err
	}

	if errors.Is(err, redis.Nil) {
		return &fSU.SpamActionStats{}, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, k int64, v *fSU.SpamActionStats) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, k int64) error {
	return nil
}

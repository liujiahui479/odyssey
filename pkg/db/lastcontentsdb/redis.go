package lastcontentsdb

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

func (s *redisKV) Get(ctx context.Context, k Key) (*fSU.UserLastContents, error) {
	res, err := s.rdb.Get(ctx, fmt.Sprintf("zl-tu-seq:%s:%s", k.ChannelID, k.ChannelUserID)).Bytes()
	if err == nil {
		pb := &fSU.UserLastContents{}
		err = proto.UnmarshalMerge(res, pb)
		return pb, err
	}

	if errors.Is(err, redis.Nil) {
		return &fSU.UserLastContents{}, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, k Key, v *fSU.UserLastContents) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, k Key) error {
	return nil
}

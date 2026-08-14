package contentchannelactiondb

import (
	"context"
	"errors"
	"fmt"

	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/go-redis/redis/v8"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/byteconv"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, key string) ([]*fSC.ChannelActionStats, error) {
	b := s.rdb.HGetAll(ctx, fmt.Sprintf("zl-ct-ch-as:%s", key))
	rb, err := b.Result()
	if err == nil {
		res := make([]*fSC.ChannelActionStats, 0, len(rb))
		for k, v := range rb {
			var pb fSC.ActionStats
			_ = proto.UnmarshalMerge(byteconv.StringToBytes(v), &pb)
			res = append(res, &fSC.ChannelActionStats{ChannelId: k, ActionStats: &pb})
		}
		return res, nil
	}

	if errors.Is(err, redis.Nil) {
		return []*fSC.ChannelActionStats{}, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, key string, val []*fSC.ChannelActionStats) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, key string) error {
	return nil
}

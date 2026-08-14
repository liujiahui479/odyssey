package userfeaturedb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	cli   redis.Cmdable
	keyFn func(k Key) string

	src db.KV[Key, *feature.UserInfo]
	ttl time.Duration
}

func NewRedisKV(
	cli redis.Cmdable,
	keyFn func(k Key) string,
	src db.KV[Key, *feature.UserInfo],
	ttl time.Duration,
) (*redisKV, error) {
	if cli == nil {
		return nil, errors.New("cli is required")
	}
	if keyFn == nil {
		return nil, errors.New("keyFn is required")
	}
	return &redisKV{cli: cli, keyFn: keyFn, src: src, ttl: ttl}, nil
}

func (s *redisKV) Get(ctx context.Context, k Key) (*feature.UserInfo, error) {
	data, err := s.cli.Get(ctx, s.keyFn(k)).Bytes()
	if err == nil {
		var f feature.UserInfo
		err = json.Unmarshal(data, &f)
		return &f, err
	}

	if errors.Is(err, redis.Nil) {
		if s.src == nil {
			return &feature.UserInfo{}, fmt.Errorf("not found: %+v", k)
		}
		got, err := s.src.Get(ctx, k)
		if err != nil {
			return &feature.UserInfo{}, err
		}
		_ = s.Set(ctx, k, got)
		return got, nil
	}
	return &feature.UserInfo{}, err
}

func (s *redisKV) Set(ctx context.Context, k Key, f *feature.UserInfo) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}

	ttl := s.ttl

	if ttl != 0 {

		variation := ttl.Seconds() * (rand.Float64() - 0.5)
		ttl += time.Duration(int64(variation)) * time.Second
	}

	return s.cli.Set(ctx, s.keyFn(k), data, ttl).Err()
}

func (s *redisKV) Del(ctx context.Context, k Key) error {
	return s.cli.Del(ctx, s.keyFn(k)).Err()
}

package dmpdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	cli   redis.Cmdable
	keyFn func(k Key) string

	src db.KV[Key, *dmp_user_thrift.UserProfile]
	ttl time.Duration
}

func NewRedisKV(
	cli redis.Cmdable,
	keyFn func(k Key) string,
	src db.KV[Key, *dmp_user_thrift.UserProfile],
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

func (s *redisKV) Get(ctx context.Context, k Key) (*dmp_user_thrift.UserProfile, error) {
	data, err := s.cli.Get(ctx, s.keyFn(k)).Bytes()
	if err == nil {
		var f dmp_user_thrift.UserProfile
		err = json.Unmarshal(data, &f)
		return &f, err
	}

	if errors.Is(err, redis.Nil) {
		if s.src == nil {
			return &dmp_user_thrift.UserProfile{}, fmt.Errorf("not found: %+v", k)
		}
		got, err := s.src.Get(ctx, k)
		if err != nil {
			return &dmp_user_thrift.UserProfile{}, err
		}
		_ = s.Set(ctx, k, got)
		return got, nil
	}
	return &dmp_user_thrift.UserProfile{}, err
}

func (s *redisKV) Set(ctx context.Context, k Key, f *dmp_user_thrift.UserProfile) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return s.cli.Set(ctx, s.keyFn(k), data, s.ttl).Err()
}

func (s *redisKV) Del(ctx context.Context, k Key) error {
	return s.cli.Del(ctx, s.keyFn(k)).Err()
}

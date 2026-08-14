package searchquerysegdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
)

type redisKV struct {
	cli   redis.Cmdable
	keyFn func(k string) string

	src db.KV[string, []string]
	ttl time.Duration
}

func NewRedisKV(
	cli redis.Cmdable,
	keyFn func(k string) string,
	src db.KV[string, []string],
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

func (s *redisKV) Get(ctx context.Context, k string) ([]string, error) {
	data, err := s.cli.Get(ctx, s.keyFn(k)).Bytes()
	if err == nil {
		var f []string
		err = json.Unmarshal(data, &f)
		return f, err
	}

	if errors.Is(err, redis.Nil) {
		if s.src == nil {
			return []string{}, fmt.Errorf("not found: %+v", k)
		}
		got, err := s.src.Get(ctx, k)
		if err != nil {
			return []string{}, err
		}
		_ = s.Set(ctx, k, got)
		return got, nil
	}
	return []string{}, err
}

func (s *redisKV) Set(ctx context.Context, k string, v []string) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.cli.Set(ctx, s.keyFn(k), data, s.ttl).Err()
}

func (s *redisKV) Del(ctx context.Context, k string) error {
	return s.cli.Del(ctx, s.keyFn(k)).Err()
}

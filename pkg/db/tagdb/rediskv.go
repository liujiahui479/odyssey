package tagdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
)

type redisKV struct {
	cli   redis.Cmdable
	keyFn func(k int64) string

	src db.KV[int64, *UserTagProfile]
	ttl time.Duration
}

func NewRedisKV(
	cli redis.Cmdable,
	keyFn func(k int64) string,
	src db.KV[int64, *UserTagProfile],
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

func (s *redisKV) Get(ctx context.Context, id int64) (*UserTagProfile, error) {
	tag := &UserTagProfile{}
	err := s.cli.Get(ctx, s.keyFn(id)).Scan(tag)
	if err != nil {
		return nil, err
	}

	if errors.Is(err, redis.Nil) {
		if s.src == nil {
			return nil, fmt.Errorf("not found: %+v", id)
		}
		got, err := s.src.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		_ = s.Set(ctx, id, got)
		return got, nil
	}
	return nil, err
}

func (s *redisKV) Set(ctx context.Context, id int64, tag *UserTagProfile) error {
	data, err := json.Marshal(tag)
	if err != nil {
		return err
	}
	return s.cli.Set(ctx, s.keyFn(id), data, s.ttl).Err()
}

func (s *redisKV) Del(ctx context.Context, id int64) error {
	return s.cli.Del(ctx, s.keyFn(id)).Err()
}

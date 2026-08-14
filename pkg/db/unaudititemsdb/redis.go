package unaudititemsdb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/go-redis/redis/v8"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

const (
	redisKeyPrefix   = "ccs:audit"
	defaultScanCount = 1 << 10
)

type redisKV struct {
	rdb  redis.Cmdable
	opt  options.KV
	data map[int64]map[string]bool
}

func NewRedisKV(rdb redis.Cmdable, opt options.KV) (*redisKV, error) {
	rKV := &redisKV{
		rdb:  rdb,
		opt:  opt,
		data: make(map[int64]map[string]bool),
	}
	if err := rKV.LoadData(); err != nil {
		return nil, err
	}
	return rKV, nil
}

func (c *redisKV) Get(ctx context.Context, k int64) (v map[string]bool, err error) {
	if v, ok := c.data[k]; ok {
		return v, nil
	}
	return make(map[string]bool), fmt.Errorf("key not found %+v", k)
}

func (c *redisKV) Set(ctx context.Context, k int64, v map[string]bool) error {
	return nil
}

func (c *redisKV) Del(ctx context.Context, k int64) error {
	return nil
}

func (c *redisKV) Reload(ctx context.Context) error {
	for _, channelID := range c.opt.ChannelIDs {
		if v, err := c.reloadOneChannel(ctx, fmt.Sprintf("%s:%d", redisKeyPrefix, channelID)); err == nil {
			c.data[channelID] = v
		} else {
			return err
		}
	}
	return nil
}

func (c *redisKV) reloadOneChannel(ctx context.Context, key string) (map[string]bool, error) {
	vMap := make(map[string]bool)
	var cursor uint64
	for {
		keys, c, err := c.rdb.SScan(ctx, key, cursor, "", defaultScanCount).Result()
		if err != nil {
			return nil, fmt.Errorf("redis sscan error: %w", err)
		}
		cursor = c
		for _, key := range keys {
			split := strings.Split(key, ":")
			if len(split) != 2 {
				log.Errorf(ctx, "invalid content key: %s", key)
				continue
			}
			contentType := "0"
			if split[0] == "ANSWER" {
				contentType = "1"
			} else if split[0] == "ARTICLE" {
				contentType = "2"
			}
			vMap[fmt.Sprintf("%s:%s", contentType, split[1])] = true
		}
		if cursor == 0 {
			break
		}
	}
	return vMap, nil
}

func (c *redisKV) LoadData() error {
	ctx, cancel := context.WithTimeout(context.Background(), c.opt.Interval)
	defer cancel()

	if err := c.Reload(ctx); err != nil {
		return err
	}

	_ = ants.Submit(func() {
		ticker := time.NewTicker(c.opt.Interval)
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), c.opt.Interval)
			err := c.Reload(ctx)
			if err != nil {
				log.Errorf(ctx, "load audit items error: %v", err)
			}
			cancel()
		}
	})
	return nil
}

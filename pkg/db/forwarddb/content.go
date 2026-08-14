package forwarddb

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/dablelv/go-huge-util/conv"
	"github.com/go-redis/redis/v8"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

type ckv[K comparable, V any] struct {
	*Forward[K, V]
}

func NewContent[K comparable, V any](rdb redis.Cmdable, opt options.KV) (db.KV[K, V], error) {
	ctx := context.Background()
	ctkv := &ckv[K, V]{
		&Forward[K, V]{
			Rdb:  rdb,
			Opt:  opt,
			Data: map[K]V{},
		},
	}

	if err := ctkv.Reload(ctx, opt.HotKey); err != nil {
		return nil, err
	}

	_ = ants.Submit(func() {
		for {
			time.Sleep(time.Minute + time.Duration(rand.Intn(60))*time.Second) //nolint:gomnd // interval + 60s
			if err := ctkv.Reload(ctx, opt.Key); err != nil {
				log.Errorf(ctx, "reload content kv key: %s, error: %v", opt.Key, err)
			}
			time.Sleep(opt.Interval + time.Duration(rand.Intn(60))*time.Second) //nolint:gomnd // interval + 60s
		}
	})

	return ctkv, nil
}

func (c *ckv[K, V]) Reload(ctx context.Context, key string) error {
	keys, errK := c.GetKeys(ctx, key)
	if errK != nil {
		return errK
	}

	log.Infof(ctx, "query key[%s] success, all %d records", key, len(keys))
	values := make([]V, 0, len(keys))
	skeys := c.SplitKeys(keys)
	for _, sks := range skeys {
		svs, err := c.GetValues(ctx, sks)
		if err != nil {
			return err
		}

		log.Infof(ctx, "reload %d keys success, all %d values", len(sks), len(svs))
		values = append(values, svs...)
	}

	if len(keys) != len(values) {
		return fmt.Errorf("keys is not equal values")
	}

	data := make(map[K]V, len(keys))
	for i, k := range keys {
		data[k] = values[i]
	}
	c.Data = data
	log.Infof(ctx, "reload key[%s] success, all %d values", key, len(c.Data))
	return nil
}

func (c *ckv[K, V]) GetValues(ctx context.Context, keys []K) ([]V, error) {
	cmds := make([]*redis.StringSliceCmd, 0, len(keys))
	_, err := c.Rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, k := range keys {
			cmds = append(cmds, pipe.SMembers(ctx, c.Opt.Prefix+conv.ToAny[string](k)))
		}
		return nil
	})
	if err != nil {
		return []V{}, fmt.Errorf("redis pipeline error: %w", err)
	}

	values := make([]V, len(cmds))
	for i, cmd := range cmds {
		var v V
		if err := cmd.ScanSlice(&v); err != nil {
			log.Warnf(ctx, "cmd result transform to slice failed %v, %s", err, cmd.String())
			continue
		}

		values[i] = v
	}
	return values, nil
}

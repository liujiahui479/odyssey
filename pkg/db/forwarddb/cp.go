package forwarddb

import (
	"context"
	"fmt"
	"math/rand"
	"reflect"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/dablelv/go-huge-util/conv"
	"github.com/go-redis/redis/v8"
	"github.com/mitchellh/mapstructure"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

const (
	defaultScanCount = 1 << 10
	batchSize        = 1 << 12
)

type Forward[K comparable, V any] struct {
	Rdb     redis.Cmdable
	RPubSub *redis.PubSub
	Opt     options.KV
	Update  UpdateFunc[K, V]
	Data    map[K]V
}

func NewForward[K comparable, V any](rdb redis.Cmdable, rps *redis.PubSub, opt options.KV, upt UpdateFunc[K, V]) (db.KV[K, V], error) {
	ctx := context.Background()
	fkv := &Forward[K, V]{
		Rdb:     rdb,
		RPubSub: rps,
		Opt:     opt,
		Update:  upt,
		Data:    map[K]V{},
	}

	if err := fkv.Reload(ctx, opt.HotKey); err != nil {
		return nil, err
	}

	_ = ants.Submit(func() {
		for {
			time.Sleep(time.Minute + time.Duration(rand.Intn(60))*time.Second)
			if err := fkv.Reload(ctx, opt.Key); err != nil {
				log.Errorf(ctx, "reload creative/promotion kv key: %s, error: %v", opt.Key, err)
			}
			time.Sleep(opt.Interval + time.Duration(rand.Intn(60))*time.Second) //nolint:gomnd // interval + 60s
		}
	})

	_ = ants.Submit(func() {
		fkv.Listen(ctx)
	})

	return fkv, nil
}

func (c *Forward[K, V]) Get(ctx context.Context, k K) (v V, err error) {
	var res V
	if v, ok := c.Data[k]; ok {
		return v, nil
	}
	return res, fmt.Errorf("key not found %+v", k)
}

func (c *Forward[K, V]) Set(ctx context.Context, k K, v V) error {
	panic("implement me")
}

func (c *Forward[K, V]) Del(ctx context.Context, k K) error {
	panic("implement me")
}

func (c *Forward[K, V]) Reload(ctx context.Context, key string) error {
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

func (c *Forward[K, V]) Listen(ctx context.Context) {
	if c.RPubSub == nil {
		return
	}

	for {
		msg, err := c.RPubSub.ReceiveMessage(ctx)
		if err != nil {
			log.Warnf(ctx, "pubsub receive message %v", err)
			time.Sleep(time.Second)
			continue
		}

		_ = c.Update(ctx, c, msg)

	}
}

func (c *Forward[K, V]) SplitKeys(keys []K) [][]K {
	var batches [][]K

	for batchSize < len(keys) {
		keys, batches = keys[batchSize:], append(batches, keys[0:batchSize:batchSize])
	}
	batches = append(batches, keys)
	return batches
}

func (c *Forward[K, V]) GetKeys(ctx context.Context, key string) ([]K, error) {
	res := make([]string, 0, defaultScanCount)
	var cursor uint64
	for {
		keys, c, err := c.Rdb.SScan(ctx, key, cursor, "", defaultScanCount).Result()
		if err != nil {
			return []K{}, fmt.Errorf("redis sscan error: %w", err)
		}
		cursor = c
		res = append(res, keys...)
		if cursor == 0 {
			break
		}
	}

	ks := make([]K, 0, len(res))
	for _, r := range res {
		k := conv.ToAny[K](r)
		ks = append(ks, k)
	}
	return ks, nil
}

func (c *Forward[K, V]) SafeValue(v V) V {
	vt := reflect.TypeOf(v)
	vv := reflect.ValueOf(v)
	if vv.IsNil() {
		return reflect.New(vt.Elem()).Interface().(V)
	}
	return v
}

func (c *Forward[K, V]) GetValues(ctx context.Context, keys []K) ([]V, error) {
	cmds := make([]*redis.StringStringMapCmd, 0, len(keys))
	_, err := c.Rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, k := range keys {
			cmds = append(cmds, pipe.HGetAll(ctx, c.Opt.Prefix+conv.ToAny[string](k)))
		}
		return nil
	})
	if err != nil {
		return []V{}, fmt.Errorf("redis pipeline error: %w", err)
	}

	values := make([]V, len(cmds))
	for i, cmd := range cmds {
		r, err := cmd.Result()
		if err != nil {
			log.Warnf(ctx, "redis hgetall cmd %v", err)
			continue
		}

		var v V
		switch reflect.TypeOf(v).Kind() {
		case reflect.Ptr:
			v = c.SafeValue(v)
			ci := CastViaJSON(r, v)
			if err = mapstructure.Decode(ci, v); err != nil {
				log.Warnf(ctx, "mapstructure decode %v", err)
				continue
			}
		default:
			ci := CastViaJSON(r, &v)
			if err = mapstructure.Decode(ci, &v); err != nil {
				log.Warnf(ctx, "mapstructure decode %v", err)
				continue
			}
		}

		values[i] = v
	}
	return values, nil
}

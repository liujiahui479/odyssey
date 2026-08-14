package itemsdb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/go-redis/redis/v8"
	"github.com/panjf2000/ants/v2"
	"github.com/spf13/cast"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
)

const (
	redisKeyAllPrefix            = "zlg-all-content:"
	redisKeyLowBudgetFreePrefix  = "zp-low-creative-free:"
	redisKeyLowBudgetCostPrefix  = "zp-low-creative-cost:"
	redisPriorWhiteListTagPrefix = "zlg-prior-recall:"
	redisKeyPriorTags            = "zlg-prior-tag"
	redisBidBoostTagPrefix       = "zlg-bid-boost-recall:"
	redisKeyBidBoostTags         = "zlg-bid-boost-tag"

	whitelistKey     = "whitelist-all"
	dateFormat       = "20060102"
	defaultScanCount = 1 << 10
)

type Inverted struct {
	Rdb    redis.Cmdable
	Opt    options.KV
	Data   map[string]macro.ItemList
	Reload func(ctx context.Context) error
}

func (c *Inverted) Get(ctx context.Context, k string) (v macro.ItemList, err error) {
	if v, ok := c.Data[k]; ok {
		return v, nil
	}
	return macro.ItemList{}, fmt.Errorf("key not found %+v", k)
}

func (c *Inverted) Set(ctx context.Context, k string, v macro.ItemList) error {
	panic("implement me")
}

func (c *Inverted) Del(ctx context.Context, k string) error {
	panic("implement me")
}

func (c *Inverted) LoadData() error {
	ctx, cancel := context.WithTimeout(context.Background(), c.Opt.Interval)
	defer cancel()

	if err := c.Reload(ctx); err != nil {
		return err
	}

	_ = ants.Submit(func() {
		ticker := time.NewTicker(c.Opt.Interval)
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), c.Opt.Interval)
			err := c.Reload(ctx)
			if err != nil {
				log.Errorf(ctx, "load inverted contents error: %v", err)
			}
			cancel()
		}
	})
	return nil
}

func (c *Inverted) GetContentByDate(ctx context.Context, rdb redis.Cmdable, key string) (macro.ItemList, error) {
	contents := make(macro.ItemList, 0, defaultScanCount)
	var cursor uint64
	for {
		keys, c, err := rdb.SScan(ctx, key, cursor, "", defaultScanCount).Result()
		if err != nil {
			return contents, fmt.Errorf("redis sscan error: %w", err)
		}
		cursor = c
		for _, key := range keys {
			split := strings.Split(key, ":")
			if len(split) != 2 { //nolint:gomnd // 2 is the content id and content type
				log.Errorf(ctx, "invalid content key: %s", key)
				continue
			}
			item := macro.ItemBuilder().
				WithContentID(cast.ToInt64(split[0])).
				WithContentType(macro.ContentType(cast.ToInt64(split[1]))).
				WithContentUnit(&macro.ContentUnit{
					ContentID:   cast.ToInt64(split[0]),
					ContentType: macro.ContentType(cast.ToInt64(split[1])),
				}).
				Build()
			contents = append(contents, item)
		}
		if cursor == 0 {
			break
		}
	}
	return contents, nil
}

func telemetryPool(recallType macro.RecallType, tag string, count int) {
	statsd.Gauge(strings.Join([]string{
		metrics.Prefix,
		"recall_pool", recallType.String(),
		"tag", tag,
	}, "."), float64(count))
}

func clear(src map[string]macro.ItemList, clr macro.ItemList) {
	wl := make(map[macro.ContentUnit]struct{}, len(clr))
	for _, v := range clr {
		if _, ok := wl[*v.ContentUnit()]; !ok {
			wl[*v.ContentUnit()] = struct{}{}
		}
	}

	for k, vs := range src {
		result := make(macro.ItemList, 0, len(vs))
		for _, v := range vs {
			if _, ok := wl[*v.ContentUnit()]; !ok {
				result = append(result, v)
			}
		}
		src[k] = result
	}
}

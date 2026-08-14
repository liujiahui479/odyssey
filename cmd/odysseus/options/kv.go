package options

import (
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
)

type KV struct {
	Redis string

	Key string

	HotKey string

	Prefix string

	Interval time.Duration

	Source string

	Cache

	PubSub string

	Service string

	SceneCode string

	Timeout time.Duration

	ActionStatsKV        string
	ChannelActionStatsKV string

	ChannelIDs []int64

	SourceList []string

	Mysql string
}

type Cache struct {
	Policy    string
	Capacity  int `validate:"required_with=Policy"`
	TTL       time.Duration
	SmoothExp bool
}

func NewCache[K comparable, V any](name string, opt Cache, source db.KV[K, V]) (db.KV[K, V], error) {
	opts := make([]db.CacheOption[K, V], 0, 3)
	opts = append(opts, db.WithTelemetryFunc[K, V](func(_ K, scene string) {
		cacheTelemetry(name, opt, scene)
	}))
	switch opt.Policy {
	case "":
	case "lru":
		opts = append(opts, db.AsLRU[K, V](opt.Capacity))
	case "lfu":
		opts = append(opts, db.AsLFU[K, V](opt.Capacity))
	case "mru":
		opts = append(opts, db.AsMRU[K, V](opt.Capacity))
	default:
		return nil, fmt.Errorf("invalid cache policy: %s", opt.Policy)
	}
	if source != nil {
		opts = append(opts, db.WithSource(source))
	}
	if opt.TTL > 0 {
		if opt.SmoothExp {
			opts = append(opts, db.WithSmoothExpires[K, V](opt.TTL))
		} else {
			opts = append(opts, db.WithExpires[K, V](opt.TTL))
		}
	}
	return db.NewCacheKV(opts...), nil
}

func cacheTelemetry(name string, opt Cache, scene string) {
	statsd.Increment(strings.Join([]string{
		metrics.Prefix,
		"kv.cache", name,
		"policy", opt.Policy,
		"ttl", opt.TTL.String(),
		"scene", scene,
	}, "."))
}

package pluginprerolldb

import (
	"context"
	"errors"
	"strings"

	"github.com/go-redis/redis/v8"
)

type pluginActKV struct {
	rdb redis.Cmdable
}

func NewPluginActKV(rdb redis.Cmdable) *pluginActKV {
	return &pluginActKV{
		rdb: rdb,
	}
}

func (r *pluginActKV) redisKey(pluginID string) string {
	return strings.Join([]string{"zlg-plugin-act", pluginID}, ":")
}

func (r *pluginActKV) Get(ctx context.Context, pluginID string) (string, error) {
	if res, err := r.rdb.Get(ctx, r.redisKey(pluginID)).Result(); err != nil {
		if errors.Is(err, redis.Nil) {
			return "0:0", nil
		}
		return "0:0", nil
	} else {
		return res, nil
	}
}

func (r *pluginActKV) Set(context.Context, string, string) error {
	return nil
}

func (r *pluginActKV) Del(context.Context, string) error {
	return nil
}

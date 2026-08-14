package pluginprerolldb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type creativeOpenPluginKV struct {
	rdb redis.Cmdable
}

func NewCreativeOpenPluginKV(rdb redis.Cmdable) *creativeOpenPluginKV {
	return &creativeOpenPluginKV{
		rdb: rdb,
	}
}

func (r *creativeOpenPluginKV) redisKey(creativeID int64) string {
	return strings.Join([]string{"zlg-cre-p-open", strconv.FormatInt(creativeID, 10)}, ":")
}

func (r *creativeOpenPluginKV) Get(ctx context.Context, creativeID int64) (bool, error) {
	res, err := r.rdb.Get(ctx, r.redisKey(creativeID)).Result()
	if err == nil {
		if res == "1" {
			return true, nil
		}
		return false, nil
	}
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	return false, err
}

func (r *creativeOpenPluginKV) Set(context.Context, int64, bool) error {
	return nil
}

func (r *creativeOpenPluginKV) Del(ctx context.Context, creativeID int64) error {
	return nil
}

package pluginprerolldb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type creativePluginKV struct {
	rdb redis.Cmdable
}

func NewCreativePluginKV(rdb redis.Cmdable) *creativePluginKV {
	return &creativePluginKV{
		rdb: rdb,
	}
}

func (r *creativePluginKV) redisKey(creativeID int64) string {
	return strings.Join([]string{"zlg-cre-p", strconv.FormatInt(creativeID, 10)}, ":")
}

func (r *creativePluginKV) Get(ctx context.Context, creativeID int64) ([]string, error) {
	res, err := r.rdb.Get(ctx, r.redisKey(creativeID)).Result()
	if err == nil {
		val := strings.Split(res, ",")
		return val, nil
	}
	if errors.Is(err, redis.Nil) {
		return []string{}, nil
	}
	return []string{}, err
}

func (r *creativePluginKV) Set(context.Context, int64, []string) error {
	return nil
}

func (r *creativePluginKV) Del(ctx context.Context, creativeID int64) error {
	return nil
}

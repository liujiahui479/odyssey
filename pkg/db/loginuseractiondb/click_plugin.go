package loginuseractiondb

import (
	"context"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
)

type historyPluginIDs struct {
	rdb redis.Cmdable
}

func NewHistoryPluginIDs(rdb redis.Cmdable) *historyPluginIDs {
	return &historyPluginIDs{
		rdb: rdb,
	}
}

func (r *historyPluginIDs) redisKey(memberID int64) string {
	return strings.Join([]string{"zplus-u-plugin", strconv.FormatInt(memberID, 10)}, ":")
}

func (r *historyPluginIDs) Get(ctx context.Context, memberID int64) (map[string]struct{}, error) {
	return r.getContent(ctx, r.redisKey(memberID)), nil
}

func (r *historyPluginIDs) getContent(ctx context.Context, key string) map[string]struct{} {
	content := map[string]struct{}{}
	var cursor uint64
	for {
		pluginIDs, c, err := r.rdb.SScan(ctx, key, cursor, "", defaultScanCount).Result()
		if err != nil {
			break
		}
		cursor = c
		for _, pluginID := range pluginIDs {
			content[pluginID] = struct{}{}
		}
		if cursor == 0 {
			break
		}
	}
	return content
}

func (r *historyPluginIDs) Set(context.Context, int64, map[string]struct{}) error {
	return nil
}

func (r *historyPluginIDs) Del(context.Context, int64) error {
	return nil
}

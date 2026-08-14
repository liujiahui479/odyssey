package loginuseractiondb

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/go-redis/redis/v8"
)

const (
	defaultScanCount = 1 << 5
)

type historyContents struct {
	rdb     redis.Cmdable
	typeMap map[string]string
}

func NewHistoryContents(rdb redis.Cmdable) *historyContents {
	return &historyContents{
		rdb:     rdb,
		typeMap: map[string]string{"0": "2", "1": "1"},
	}
}

func (r *historyContents) redisKey(memberID int64) string {
	return strings.Join([]string{"zplus-u-cnt", strconv.FormatInt(memberID, 10)}, ":")
}

func (r *historyContents) Get(ctx context.Context, memberID int64) (map[string]struct{}, error) {
	return r.getContent(ctx, r.redisKey(memberID)), nil
}

func (r *historyContents) getContent(ctx context.Context, key string) map[string]struct{} {
	content := map[string]struct{}{}
	var cursor uint64
	for {
		contentIDTypes, c, err := r.rdb.SScan(ctx, key, cursor, "", defaultScanCount).Result()
		if err != nil {
			break
		}
		cursor = c
		for _, contentIDType := range contentIDTypes {
			if split := strings.Split(contentIDType, ":"); len(split) != 2 {
				log.Errorf(ctx, "invalid content key: %s", key)
				continue
			} else {
				content[split[0]+":"+r.typeMap[split[1]]] = struct{}{}
			}
		}
		if cursor == 0 {
			break
		}
	}
	return content
}

func (r *historyContents) Set(context.Context, int64, map[string]struct{}) error {
	return nil
}

func (r *historyContents) Del(context.Context, int64) error {
	return nil
}

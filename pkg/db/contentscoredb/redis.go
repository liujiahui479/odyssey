package contentscoredb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, key contentdb.Key) (*model.ScoreStats, error) {
	var scoreStats model.ScoreStats
	err := s.rdb.HGetAll(ctx, redisKey(key)).Scan(&scoreStats)
	if err == nil || errors.Is(err, redis.Nil) {
		return &scoreStats, nil
	}

	return nil, err
}

func (s *redisKV) Set(ctx context.Context, key contentdb.Key, v *model.ScoreStats) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, key contentdb.Key) error {
	return nil
}

func redisKey(key contentdb.Key) string {
	return strings.Join([]string{
		"cn-score-pcvr",
		time.Now().Format("20060102"),
		strconv.FormatInt(key.ID, 10),
		contentTypeValue(key.Type),
	}, ":")
}

func contentTypeValue(contentType macro.ContentType) string {
	switch contentType {
	case macro.ContentType_ANSWER:
		return "1"
	case macro.ContentType_POST:
		return "2"
	case macro.ContentType_QUESTION:
		return "3"
	case macro.ContentType_ZVIDEO:
		return "4"
	}
	return ""
}

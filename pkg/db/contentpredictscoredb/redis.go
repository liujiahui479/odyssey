package contentpredictscoredb

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/spf13/cast"
)

const (
	windowNum = 4
	keyPrefix = "zlg-fr-new"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, k string) (float64, error) {
	avgScore := 0.0
	keys := readFinishReadRedisKey(k, windowNum, "value")
	countKeys := readFinishReadRedisKey(k, windowNum, "num")
	scores, err1 := s.rdb.MGet(ctx, keys...).Result()
	counts, err2 := s.rdb.MGet(ctx, countKeys...).Result()

	if err1 == nil && err2 == nil && len(scores) == len(counts) {
		s, c := 0.0, 0.0
		for idx, score := range scores {
			if score == nil || counts[idx] == nil {
				continue
			}
			if count := cast.ToFloat64(counts[idx].(string)); count > 0.0 {
				s += cast.ToFloat64(score)
				c += count
			}
		}
		if c > 0.0 {
			avgScore = s / c
		}
	}

	return avgScore, err1
}

func (s *redisKV) Set(ctx context.Context, k string, v float64) error {
	key := GetFinishReadRedisKey(k)
	_, err := s.rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.IncrByFloat(ctx, key+":value", v)
		pipe.IncrByFloat(ctx, key+":num", 1.0)
		pipe.Expire(ctx, key+":value", 2*time.Hour)
		pipe.Expire(ctx, key+":num", 2*time.Hour)
		return nil
	})
	return err
}

func (s *redisKV) Del(ctx context.Context, k string) error {
	return nil
}

func GetQuarterSuffix(now time.Time, gap int) string {
	t := now.Add(time.Duration(gap*15) * time.Minute)
	day := t.Day()
	hour := t.Hour()
	quarter := t.Minute() / 15
	return fmt.Sprintf("%d%d%d", day, hour, quarter)
}

func GetFinishReadRedisKey(key string) string {
	t := time.Now()
	return fmt.Sprintf("%s:%s:%s", keyPrefix, key, GetQuarterSuffix(t, 0))
}

func readFinishReadRedisKey(key string, nums int, suffix string) []string {
	res := make([]string, 0)
	t := time.Now()

	for i := 1; i <= nums; i++ {
		res = append(res, fmt.Sprintf("%s:%s:%s:%s", keyPrefix, key, GetQuarterSuffix(t, -i), suffix))
	}
	return res
}

package materialgroupdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/go-redis/redis/v8"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type redisKV struct {
	rdb redis.Cmdable
}

func NewRedisKV(rdb redis.Cmdable) *redisKV {
	return &redisKV{rdb: rdb}
}

func (s *redisKV) Get(ctx context.Context, key Key) ([]*model.Material, error) {
	mgIDs, err := s.getMaterialGroupID(ctx, key.CreativeID)
	if err != nil {
		return nil, fmt.Errorf("get [%d] material group id failed: %w", key.CreativeID, err)
	}
	var mg []*model.Material
	for _, mgID := range mgIDs {
		materials, err := s.getMaterials(ctx, mgID, key.NoArticleImage)
		if err != nil {
			log.Errorf(ctx, "get [%d] material group failed, %v", mgID, err)
			continue
		}
		mg = append(mg, materials...)
	}
	return mg, nil
}

func (s *redisKV) getMaterialGroupID(ctx context.Context, creativeID int64) ([]int64, error) {
	result, err := s.rdb.HGet(ctx, creativeGroupRedisKey(creativeID), "materials").Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("redis hget [%d] materials failed: %w", creativeID, err)
	}
	idsStr := lo.Filter(strings.Split(result, ","), noEmptyString)
	ids := make([]int64, 0, len(idsStr))
	for _, materialGroupID := range idsStr {
		id, err := strconv.ParseInt(materialGroupID, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid material group id [%s]: %w", materialGroupID, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func creativeGroupRedisKey(creativeID int64) string {
	return "zl-mg:" + strconv.FormatInt(creativeID, 10)
}

func (s *redisKV) getMaterials(ctx context.Context, mgID int64, noArticleImage bool) ([]*model.Material, error) {
	data, err := s.rdb.HGetAll(ctx, materialGroupRedisKey(mgID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("redis hgetall [%s] failed: %w", materialGroupRedisKey(mgID), err)
	}
	titles := lo.Filter(append(strings.Split(data["title"], ","), strings.Split(data["aiTitle"], ",")...), noEmptyString)
	descs := lo.Filter(append(strings.Split(data["desc"], ","), strings.Split(data["aiDesc"], ",")...), noEmptyString)
	images := lo.Filter(append(strings.Split(data["image"], ","), strings.Split(data["aiImage"], ",")...), noEmptyString)
	if !noArticleImage {
		images = append(images, lo.Filter(strings.Split(data["articleImage"], ","), noEmptyString)...)
	}

	materials := make([]*model.Material, 0, len(titles)*len(descs)*len(images))
	for _, tid := range titles {
		titleID, err := strconv.ParseInt(tid, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid title id [%s]: %w", tid, err)
		}
		for _, did := range descs {
			descID, err := strconv.ParseInt(did, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid desc id [%s]: %w", did, err)
			}
			for _, id := range images {
				imageID, err := strconv.ParseInt(id, 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid image id[%s]: %w", id, err)
				}
				material := &model.Material{
					GroupID: mgID,
					TitleID: titleID,
					DescID:  descID,
					ImageID: imageID,
				}
				materials = append(materials, material)
			}
		}
	}
	return materials, nil
}

func noEmptyString(item string, _ int) bool { return item != "" }

func materialGroupRedisKey(mgID int64) string {
	return "zl-m-group:" + strconv.FormatInt(mgID, 10)
}

func (s *redisKV) Set(ctx context.Context, k Key, v []*model.Material) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, k Key) error {
	return nil
}

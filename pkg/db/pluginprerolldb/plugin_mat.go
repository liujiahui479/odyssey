package pluginprerolldb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pluginMaterialKV struct {
	rdb redis.Cmdable
}

func NewPluginMaterialKV(rdb redis.Cmdable) *pluginMaterialKV {
	return &pluginMaterialKV{
		rdb: rdb,
	}
}

func (r *pluginMaterialKV) redisKey(pluginID string) string {
	return strings.Join([]string{"zlg-p-mat", pluginID}, ":")
}

func (r *pluginMaterialKV) Get(ctx context.Context, pluginID string) ([]*model.Material, error) {
	data, err := r.rdb.HGetAll(ctx, r.redisKey(pluginID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("redis hgetall [%s] failed: %w", r.redisKey(pluginID), err)
	}
	titles := lo.Filter(strings.Split(data["title"], ","), noEmptyString)
	images := lo.Filter(strings.Split(data["image"], ","), noEmptyString)

	materials := make([]*model.Material, 0, len(titles)*len(images))
	for _, tid := range titles {
		titleID, err := strconv.ParseInt(tid, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid plugin title id [%s]: %w", tid, err)
		}
		for _, id := range images {
			imageID, err := strconv.ParseInt(id, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid plugin image id[%s]: %w", id, err)
			}
			material := &model.Material{
				TitleID: titleID,
				ImageID: imageID,
			}
			materials = append(materials, material)
		}
	}
	return materials, nil
}

func noEmptyString(item string, _ int) bool { return item != "" }

func (r *pluginMaterialKV) Set(context.Context, string, []*model.Material) error {
	return nil
}

func (r *pluginMaterialKV) Del(context.Context, string) error {
	return nil
}

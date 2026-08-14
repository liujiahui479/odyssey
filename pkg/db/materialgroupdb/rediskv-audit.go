package materialgroupdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type redisKVAudit struct {
	rdb redis.Cmdable
}

func NewRedisKVAudit(rdb redis.Cmdable) *redisKVAudit {
	return &redisKVAudit{rdb: rdb}
}

func auditMaterialGroupRedisKey(k Key) string {
	return strings.Join([]string{
		"zl-ch-mg-a",
		strconv.FormatInt(k.CreativeID, 10),
		strconv.FormatInt(k.ChannelID, 10),
	}, ":")
}

func (s *redisKVAudit) Get(ctx context.Context, k Key) ([]*model.Material, error) {
	result, err := s.rdb.SMembers(ctx, auditMaterialGroupRedisKey(k)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	materials := make([]*model.Material, 0, len(result))

	for _, comb := range result {
		detail := strings.Split(comb, ":")
		if len(detail) < 4 { //nolint:gomnd // data format: $materialGroupId:$titleId:$descId:$imageId
			return nil, fmt.Errorf("invalid material group detail: %s", comb)
		}
		groupID, err := strconv.ParseInt(detail[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid material group detail: %s, %w", comb, err)
		}
		titleID, err := strconv.ParseInt(detail[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid material group detail: %s, %w", comb, err)
		}
		descID, err := strconv.ParseInt(detail[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid material group detail: %s, %w", comb, err)
		}
		imageID, err := strconv.ParseInt(detail[3], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid material group detail: %s, %w", comb, err)
		}

		materials = append(materials, &model.Material{
			GroupID: groupID,
			TitleID: titleID,
			DescID:  descID,
			ImageID: imageID,
		})
	}
	return materials, nil
}

func (s *redisKVAudit) Set(ctx context.Context, k Key, v []*model.Material) error {
	return nil
}

func (s *redisKVAudit) Del(ctx context.Context, k Key) error {
	return nil
}

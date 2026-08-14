package indexdb

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	towerIndexdb "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"

	"github.com/chenyanchen/db"
)

type CpDB[K comparable, V any] struct {
	IndexLoader *towerIndexdb.IndexLoader
}

var _ db.KV[model.FrameUniqueID, []*promotion.CreativePromotion] = (*CpDB[model.FrameUniqueID, []*promotion.CreativePromotion])(nil)

func NewCpDB[K comparable, V any](indexLoader *towerIndexdb.IndexLoader) *CpDB[K, V] {
	return &CpDB[K, V]{
		IndexLoader: indexLoader,
	}
}

func (c *CpDB[K, V]) Get(ctx context.Context, key K) (V, error) {

	frameKey, ok := any(key).(model.FrameUniqueID)
	if !ok {
		var zero V
		return zero, errors.New("key must be convertible to FrameUniqueID")
	}
	cpDatas := c.IndexLoader.Get(frameKey)
	return any(cpDatas).(V), nil
}

func (c *CpDB[K, V]) Set(ctx context.Context, key K, value V) error {

	return errors.New("set operation not supported for read-only IndexLoader")
}

func (c *CpDB[K, V]) Del(ctx context.Context, key K) error {

	return errors.New("delete operation not supported for read-only IndexLoader")
}

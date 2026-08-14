package rtadb

import (
	"context"

	"gorm.io/gorm"
)

const (
	stateOpen = 1
)

type RTAInfoDao struct {
	orm *gorm.DB
}

func NewRTAInfoDao(orm *gorm.DB) *RTAInfoDao {
	return &RTAInfoDao{orm: orm}
}

func (r *RTAInfoDao) Items(ctx context.Context) ([]*RtaInfoModel, error) {
	items := make([]*RtaInfoModel, 0, 50)
	err := r.orm.WithContext(ctx).Where("state = ?", stateOpen).Find(&items).Error
	return items, err
}

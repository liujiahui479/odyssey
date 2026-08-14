package rtadb

import "time"

type RtaInfoModel struct {
	ID            int64     `gorm:"column:id;primary_key"`
	Token         string    `gorm:"column:token"`
	QPSRate       int64     `gorm:"column:qps_rate"`
	BidURL        string    `gorm:"column:bid_url"`
	AdvertiserIDs string    `gorm:"column:advertiser_ids"`
	BlockRule     string    `gorm:"column:blockrule"`
	State         int8      `gorm:"column:state"`
	Version       int64     `gorm:"column:version"`
	RequestFields string    `gorm:"column:request_fields"`
	CreatedAt     time.Time `gorm:"column:created_at;<-:false"`
	UpdatedAt     time.Time `gorm:"column:updated_at;<-:false"`
}

func (m *RtaInfoModel) TableName() string {
	return "rta_info"
}

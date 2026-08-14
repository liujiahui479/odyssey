package billinglogic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"gorm.io/gorm"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type firstBidBillng struct {
	orm                   *gorm.DB
	data                  *model.AdZoneInfo
	searchOCPXMinBidPrice float64
}

func NewFirstBidBilling(db *gorm.DB, interval time.Duration, searchOCPXMinBidPrice float64) (*firstBidBillng, error) {
	billing := &firstBidBillng{
		orm:                   db,
		searchOCPXMinBidPrice: searchOCPXMinBidPrice,
	}
	ctx, cancel := context.WithTimeout(context.Background(), interval)
	defer cancel()
	err := billing.loadData(ctx)
	if err != nil {
		return nil, fmt.Errorf("load ad_zone data error error: %w", err)
	}
	if billing.data == nil {
		return nil, fmt.Errorf("load ad_zone data is nil")
	}
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			ctx, cancel = context.WithTimeout(context.Background(), interval)
			err = billing.loadData(ctx)
			cancel()
			if err != nil {
				log.Errorf(ctx, "load ad_zone data error error: %v", err)
			}
		}
	}()

	return billing, nil
}

func (b *firstBidBillng) Prepare() error { return nil }

func (b *firstBidBillng) Destroy() error { return nil }

func (b *firstBidBillng) Process(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) error {
	cpcMinBid := b.miniBidPrice()
	for _, item := range items {
		i, _ := model.GetItemContext(item)

		i.Cost = i.BidPrice
		switch i.CP.PI.CostType {
		case model.CostTypeCPC:
			i.Cost = max(i.Cost, cpcMinBid)
		case model.CostTypeOCPX:
			i.Cost = max(i.Cost, b.searchOCPXMinBidPrice)
		}
	}
	return nil
}

func (b *firstBidBillng) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) error {
	return errors.New("fallback not implemented")
}

func (b *firstBidBillng) miniBidPrice() float64 {
	if b.data == nil {
		return minBidPrice
	}
	return b.data.CPCBidFloor
}

func (b *firstBidBillng) loadData(ctx context.Context) error {
	zoneInfo := &model.AdZoneInfo{}
	db := b.orm.WithContext(ctx).Table("zone").Where("id = ?", model.SearchZoneID).First(zoneInfo)
	if db.Error == nil && zoneInfo != nil {
		b.data = zoneInfo
	}
	return db.Error
}

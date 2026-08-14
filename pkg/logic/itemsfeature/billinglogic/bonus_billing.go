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

type bonusBulling struct {
	orm  *gorm.DB
	data *model.AdZoneInfo
}

func NewBonusBulling(db *gorm.DB, interval time.Duration) (*bonusBulling, error) {
	bb := &bonusBulling{
		orm: db,
	}
	ctx, cancel := context.WithTimeout(context.Background(), interval)
	defer cancel()
	err := bb.loadData(ctx)
	if err != nil {
		return nil, fmt.Errorf("load ad_zone data error error: %w", err)
	}
	if bb.data == nil {
		return nil, fmt.Errorf("load ad_zone data is nil")
	}
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			ctx, cancel = context.WithTimeout(context.Background(), interval)
			err = bb.loadData(ctx)
			cancel()
			if err != nil {
				log.Errorf(ctx, "load ad_zone data error error: %v", err)
			}
		}
	}()

	return bb, nil
}

func (b *bonusBulling) Prepare() error { return nil }

func (b *bonusBulling) Destroy() error { return nil }

func (b *bonusBulling) Process(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) error {
	cpcMinBid := b.miniBidPrice()
	for index, item := range items {
		i, _ := model.GetItemContext(item)
		if index == len(items)-1 {
			i.Cost = i.BidPrice
		} else {
			j, _ := model.GetItemContext(items[index+1])
			i.Cost = (j.ECPM-i.Allowance)/i.PredictCTR + 1
		}

		if i.Cost > i.BidPrice {
			i.Cost = i.BidPrice
		}
		switch i.CP.PI.CostType {
		case model.CostTypeCPC:
			i.Cost = max(i.Cost, cpcMinBid)
		default:
			i.Cost = max(i.Cost, ocpcMinBidPrice)
		}
	}
	return nil
}

func (b *bonusBulling) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) error {
	return errors.New("fallback not implemented")
}

func (b *bonusBulling) miniBidPrice() float64 {
	if b.data == nil {
		return minBidPrice
	}
	return b.data.CPCBidFloor
}

func (b *bonusBulling) loadData(ctx context.Context) error {
	zoneInfo := &model.AdZoneInfo{}
	db := b.orm.WithContext(ctx).Table("zone").Where("id = ?", model.ZoneID).First(zoneInfo)
	if db.Error == nil && zoneInfo != nil {
		b.data = zoneInfo
	}
	return db.Error
}

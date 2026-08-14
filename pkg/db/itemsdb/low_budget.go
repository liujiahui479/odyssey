package itemsdb

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

type RLowBudget struct {
	*Inverted
	blacklistkv []db.KV[string, macro.ItemList]
}

func NewRLowBudget(rdb redis.Cmdable, opt options.KV, wl []db.KV[string, macro.ItemList]) (db.KV[string, macro.ItemList], error) {
	lbkv := &RLowBudget{
		&Inverted{
			Rdb:  rdb,
			Opt:  opt,
			Data: map[string]macro.ItemList{},
		},
		wl,
	}
	lbkv.Inverted.Reload = lbkv.Reload
	if err := lbkv.LoadData(); err != nil {
		return nil, err
	}
	return lbkv, nil
}

func (c *RLowBudget) Reload(ctx context.Context) error {
	result, err := c.loadContents(ctx)
	if err != nil {
		return err
	}

	if c.blacklistkv != nil {
		for _, blacklistkv := range c.blacklistkv {
			if clr, err := blacklistkv.Get(ctx, whitelistKey); err == nil {
				clear(result, clr)
			}
		}
	}

	c.Data = result
	return nil
}

func (c *RLowBudget) loadContents(ctx context.Context) (map[string]macro.ItemList, error) {

	contentMap := make(map[string]macro.ItemList)

	now := time.Now()
	todayDate := now.Format(dateFormat)

	freePrefix := redisKeyLowBudgetFreePrefix + todayDate
	freeContents, err := c.GetContentByDate(ctx, c.Rdb, freePrefix)
	if err != nil {
		return nil, fmt.Errorf("get lowBudget.free contents by date (%s) error: %w", todayDate, err)
	}
	if len(freeContents) > 0 {
		contentMap[freePrefix] = freeContents
	}

	telemetryPool(macro.RecallType_TagFollow, "free", len(freeContents))

	costPrefix := redisKeyLowBudgetCostPrefix + todayDate
	costContents, err := c.GetContentByDate(ctx, c.Rdb, costPrefix)
	if err != nil {
		return nil, fmt.Errorf("get lowBudget.cost contents by date (%s) error: %w", todayDate, err)
	}
	if len(costContents) > 0 {
		contentMap[costPrefix] = costContents
	}

	telemetryPool(macro.RecallType_TagFollow, "cost", len(costContents))

	return contentMap, nil
}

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

type RAll struct {
	*Inverted
	blacklistkv []db.KV[string, macro.ItemList]
}

func NewRALL(rdb redis.Cmdable, opt options.KV, wl []db.KV[string, macro.ItemList]) (db.KV[string, macro.ItemList], error) {
	akv := &RAll{
		&Inverted{
			Rdb:  rdb,
			Opt:  opt,
			Data: map[string]macro.ItemList{},
		},
		wl,
	}
	akv.Inverted.Reload = akv.Reload
	if err := akv.LoadData(); err != nil {
		return nil, err
	}

	return akv, nil
}

func (c *RAll) Reload(ctx context.Context) error {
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

func (c *RAll) loadContents(ctx context.Context) (map[string]macro.ItemList, error) {

	contentMap := make(map[string]macro.ItemList)

	now := time.Now()
	todayDate := now.Format(dateFormat)
	todayContents, err := c.GetContentByDate(ctx, c.Rdb, redisKeyAllPrefix+todayDate)
	if err != nil {
		return nil, fmt.Errorf("get content by date (%s) error: %w", todayDate, err)
	}

	contentMap[todayDate] = todayContents

	tomorrowDate := now.AddDate(0, 0, 1).Format(dateFormat)
	tomorrowContents, err := c.GetContentByDate(ctx, c.Rdb, redisKeyAllPrefix+tomorrowDate)
	if err != nil {
		return nil, fmt.Errorf("get content by date (%s) error: %w", tomorrowDate, err)
	}

	contentMap[tomorrowDate] = tomorrowContents

	telemetryPool(macro.RecallType_AllRecall, "today", len(todayContents))
	return contentMap, nil
}

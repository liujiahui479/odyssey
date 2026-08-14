package itemsdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

type RBidBoost struct {
	*Inverted
}

func NewRBidBoost(rdb redis.Cmdable, opt options.KV) (db.KV[string, macro.ItemList], error) {
	bkv := &RBidBoost{
		&Inverted{
			Rdb:  rdb,
			Opt:  opt,
			Data: map[string]macro.ItemList{},
		},
	}
	bkv.Inverted.Reload = bkv.Reload
	if err := bkv.LoadData(); err != nil {
		return nil, err
	}
	return bkv, nil
}

func (c *RBidBoost) Reload(ctx context.Context) error {
	result, err := c.loadContents(ctx)
	if err != nil {
		return err
	}

	c.Data = result
	return nil
}

func (c *RBidBoost) loadContents(ctx context.Context) (map[string]macro.ItemList, error) {
	tags, err := c.allTags(ctx)
	if err != nil {
		return nil, fmt.Errorf("get bidBoost.allTags error: %w", err)
	}
	contentMap := make(map[string]macro.ItemList)
	allList := make(macro.ItemList, 0, defaultScanCount)
	for _, tag := range tags {
		redisKey := redisBidBoostTagPrefix + tag
		contents, err := c.GetContentByDate(ctx, c.Rdb, redisKey)
		if err != nil {
			log.Errorf(ctx, "load bidBoost contents error: %v redis key:%s", err, redisKey)
			continue
		}
		if len(contents) > 0 {
			contentMap[tag] = contents
			allList = append(allList, contents...)
		}

		telemetryPool(macro.RecallType_Bid, tag, len(contents))
	}
	if len(allList) > 0 {
		contentMap[whitelistKey] = allList
	}
	return contentMap, nil
}

func (c *RBidBoost) allTags(ctx context.Context) ([]string, error) {
	var cursor uint64
	tags := make([]string, 0, defaultScanCount)
	for {
		keys, c, err := c.Rdb.SScan(ctx, redisKeyBidBoostTags, cursor, "", defaultScanCount).Result()
		if err != nil {
			return tags, fmt.Errorf("redis sscan error: %w", err)
		}
		cursor = c
		if len(keys) > 0 {
			tags = append(tags, keys...)
		}
		if cursor == 0 {
			break
		}
	}
	return tags, nil
}

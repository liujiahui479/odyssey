package advertiserchannellimitdb

import (
	"context"
	"fmt"
	"strconv"
	"sync"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
)

const (
	Key = "advertiser_channel_limit"
)

type DB struct {
	mu     sync.RWMutex
	limits map[int64]map[int64]struct{}
}

func NewApolloDB() (*DB, error) {
	db := &DB{}
	if err := db.Update(config.GetString(Key, "[]")); err != nil {
		return nil, err
	}

	config.MonitorNamespace(config.DefaultNamespace, func(key string, _ config.ChangeType, change *config.Change) {
		if key != Key {
			return
		}
		if err := db.Update(change.NewValue); err != nil {
			log.Errorf(context.Background(), "update %s error: %+v", Key, err)
		}
	})

	return db, nil
}

func (db *DB) Update(raw string) error {
	limits, err := db.parse(raw)
	if err != nil {
		return err
	}

	db.mu.Lock()
	db.limits = limits
	db.mu.Unlock()
	return nil
}

func (db *DB) Get(advertiserID int64) (map[int64]struct{}, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	val, ok := db.limits[advertiserID]
	return val, ok
}

func (db *DB) parse(raw string) (map[int64]map[int64]struct{}, error) {
	limits := make(map[int64]map[int64]struct{})
	if raw == "" {
		return limits, nil
	}

	var conf []map[string][]int64

	if err := json.Unmarshal([]byte(raw), &conf); err != nil {
		return nil, fmt.Errorf("parse %s failed: %w", Key, err)
	}

	for _, item := range conf {
		for advertiserID, channelIDs := range item {
			advertiserID, err := strconv.ParseInt(advertiserID, 10, 64)
			if err != nil {
				continue
			}
			channelSet, ok := limits[advertiserID]
			if !ok {
				channelSet = make(map[int64]struct{}, len(channelIDs))
				limits[advertiserID] = channelSet
			}
			for _, channelID := range channelIDs {
				channelSet[channelID] = struct{}{}
			}
		}
	}
	return limits, nil
}

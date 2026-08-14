package rtadb

import (
	"context"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/zplus/zplus_rta"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	statsdSyncRtaErr = "zplus-odyssey.sync.rta.err.count"
)

type RtaConfigCache struct {
	dao *RTAInfoDao

	RtaConfigs             []*zplus_rta.RtaInfo
	MAdvertiserToRtaConfig map[int64]*zplus_rta.RtaInfo
}

func NewRtaConfigCache(dao *RTAInfoDao, interval time.Duration) (*RtaConfigCache, error) {
	c := &RtaConfigCache{
		dao:                    dao,
		MAdvertiserToRtaConfig: map[int64]*zplus_rta.RtaInfo{},
	}

	if err := c.sync(); err != nil {
		return nil, err
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			if err := c.sync(); err != nil {
				log.Errorf(context.Background(), "[syncRtaErr] err: %+v", err)
			}
		}
	}()

	return c, nil
}

func (c *RtaConfigCache) sync() error {
	ctx := context.Background()

	rtaInfoModels, err := c.dao.Items(ctx)
	if err != nil {
		log.Warnf(ctx, "[syncRtaErr] err: %+v", err)
		statsd.Increment(statsdSyncRtaErr)
		return err
	}

	rtaConfigs := c.toRtaInfos(rtaInfoModels)
	c.RtaConfigs = rtaConfigs
	c.MAdvertiserToRtaConfig = c.buildAdvertiserIndex(ctx, rtaConfigs)

	return nil
}

func (c *RtaConfigCache) toRtaInfos(models []*RtaInfoModel) []*zplus_rta.RtaInfo {
	rtaProtocolMap := map[string]zplus_rta.ProtocolTyp{
		"395fec1055d1ab67": zplus_rta.ProtocolZH,
	}
	infos := make([]*zplus_rta.RtaInfo, 0, len(models))
	for _, m := range models {
		info := &zplus_rta.RtaInfo{
			Token:         m.Token,
			RTAProtocol:   rtaProtocolMap[m.Token],
			QpsRate:       m.QPSRate,
			BidUrl:        m.BidURL,
			AdvertiserIDs: m.AdvertiserIDs,
			BlockRule:     m.BlockRule,
			RequestFields: m.RequestFields,
			Status:        int(m.State),
			Frequency:     0,
		}
		info.ParseBlockConfig()
		info.ParseRequestFields()
		infos = append(infos, info)
	}
	return infos
}

func (c *RtaConfigCache) buildAdvertiserIndex(ctx context.Context, infos []*zplus_rta.RtaInfo) map[int64]*zplus_rta.RtaInfo {
	index := make(map[int64]*zplus_rta.RtaInfo, len(infos))
	for _, info := range infos {
		for _, raw := range strings.Split(info.AdvertiserIDs, ",") {
			advertiserID, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
			if err != nil {
				log.Errorf(ctx, "[buildAdvertiserIndexErr] parse advertiserID: %s err: %+v", raw, err)
				continue
			}
			index[advertiserID] = info
		}
	}
	return index
}

func (c *RtaConfigCache) GetRtaConfigByAdvertiserID(advertiserID int64) *zplus_rta.RtaInfo {
	return c.MAdvertiserToRtaConfig[advertiserID]
}

func (c *RtaConfigCache) IsRtaAdvertiser(advertiserID int64) bool {
	_, ok := c.MAdvertiserToRtaConfig[advertiserID]
	return ok
}

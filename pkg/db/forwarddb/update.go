package forwarddb

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/byteconv"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ServingMsg struct {
	Pt                string `json:"pt"`
	Level             int8   `json:"serving_level"`
	ZocaLevel         int8   `json:"zoca_serving_level"`
	MessageType       int    `json:"message_type"`
	ServingLevels     string `json:"serving_levels"`
	ZocaServingLevels string `json:"zoca_serving_levels"`
}

type ZmLowBudgetRedisChannelMessage struct {
	PreciseServingLevel int8    `json:"precise_serving_level"`
	ExpireTime          int64   `json:"expire_time"`
	CreativeIDs         []int64 `json:"creative_ids"`
	Typ                 int     `json:"typ"`
}

const (
	ServingMsgTypeUpdate = 1
	ServingMsgTypeEnd    = 2
)

const (
	ZmLowBudgetUpdate = 1
	ZmLowBudgetDel    = 2
)

type UpdateFunc[K comparable, V any] func(ctx context.Context, kv db.KV[K, V], msg *redis.Message) error

func UpdateBudget(ctx context.Context, kv db.KV[string, *model.PromotionInfo], msg *redis.Message) error {
	var sm ServingMsg
	err := json.Unmarshal(byteconv.StringToBytes(msg.Payload), &sm)
	if err != nil {
		log.Errorf(ctx, "update pt channel json unmarshal err: %+v, msg: %s", err, msg.Payload)
	}

	val, err := kv.Get(ctx, sm.Pt)
	if err != nil {
		statsd.Increment(fmt.Sprintf("%s.servinglevel.ad.%s.sl.error", metrics.Prefix, strings.Trim(sm.Pt, "pt:")))
		return err
	}

	val.ServingLevel = sm.Level
	if sm.ZocaLevel >= 0 {
		val.ZocaServingLevel = sm.ZocaLevel
	}

	switch sm.MessageType {
	case ServingMsgTypeEnd:
		endServingLevels(val)
	case ServingMsgTypeUpdate:
		err = updateServingLevels(val, sm.ServingLevels, sm.ZocaServingLevels)
		if err != nil {
			log.Warnf(ctx, "update %s failed: %v", sm.Pt, err)
		}
	}

	statsd.Increment(fmt.Sprintf("%s.servinglevel.ad.%d.sl.%d.zsl.%d", metrics.Prefix, val.AdID, val.ServingLevel, val.ZocaServingLevel))
	return nil
}

func UpdateLowBudget(ctx context.Context, kv db.KV[int64, *model.LBCreativeInfo], msg *redis.Message) error {
	var zm ZmLowBudgetRedisChannelMessage
	err := json.Unmarshal(byteconv.StringToBytes(msg.Payload), &zm)
	if err != nil {
		log.Errorf(ctx, "update pt channel json unmarshal err: %+v, msg: %s", err, msg.Payload)
	}
	for _, id := range zm.CreativeIDs {
		val, err := kv.Get(ctx, id)
		if err != nil {
			statsd.Increment(fmt.Sprintf("%s.servinglevel.creative.%d.pzsl.error", metrics.Prefix, id))
			continue
		}

		switch zm.Typ {
		case ZmLowBudgetUpdate:
			val.Expire = zm.ExpireTime
			val.PreciseServingLevel = int64(zm.PreciseServingLevel)
		case ZmLowBudgetDel:
			val.Expire = 1668166343
			val.PreciseServingLevel = 0
		}
		statsd.Increment(fmt.Sprintf("%s.servinglevel.creative.%d.pzsl.%d", metrics.Prefix, id, val.PreciseServingLevel))
	}
	return nil
}

func endServingLevels(pi *model.PromotionInfo) {
	endSls := make(map[string]int, 2)
	for date := range pi.ServingLevels {
		endSls[date] = int(model.XgFqQuit)
	}

	endZocaSls := make(map[string]int, 2)
	for date := range pi.ZocaServingLevels {
		endZocaSls[date] = model.XgZocaFqQuit
	}

	pi.ServingLevels = endSls
	pi.ZocaServingLevels = endZocaSls
}

func updateServingLevels(pi *model.PromotionInfo, slStr, zocaSlStr string) error {
	if slStr != "" {
		upSls := make(map[string]int, 2)
		err := json.Unmarshal(byteconv.StringToBytes(slStr), &upSls)
		if err != nil {
			return err
		}
		pi.ServingLevels = upSls
	}

	if zocaSlStr != "" {
		upZocaSls := make(map[string]int, 2)
		err := json.Unmarshal(byteconv.StringToBytes(zocaSlStr), &upZocaSls)
		if err != nil {
			return err
		}
		pi.ZocaServingLevels = upZocaSls
	}

	return nil
}

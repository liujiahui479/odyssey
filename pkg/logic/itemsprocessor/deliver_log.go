package itemsprocessor

import (
	"context"
	"errors"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/turbo/reflect_log"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
)

type deliverLogger struct {
	kafka       kafka.Producer
	virtualZone bool
	isDev       bool
	fieldsPath  map[string]map[string]string
}

func NewDeliverLogger(kp kafka.Producer, virtualZone, isDev bool) (*deliverLogger, error) {
	logField := config.GetString("deliver_log_fields_epath", "")
	fieldsPath := make(map[string]map[string]string)
	if err := json.Unmarshal([]byte(logField), &fieldsPath); err != nil {
		log.Errorf(context.Background(), "log config map json unmarshal failed, Error:%v\n", err)
		return nil, err
	}

	return &deliverLogger{
		kafka:       kp,
		virtualZone: virtualZone,
		isDev:       isDev,
		fieldsPath:  fieldsPath,
	}, nil
}

func (f *deliverLogger) Prepare() error { return nil }

func (f *deliverLogger) Destroy() error { return nil }

func (f *deliverLogger) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) (macro.ItemList, error) {
	ctxCache := reflect_log.NewReflectCache(ctx)
	userCache := reflect_log.NewReflectCache(user)

	for _, item := range items {
		itemCache := reflect_log.NewReflectCache(item)
		logMsg := make(map[string]string, 0)
		ctxCache.BuildString(f.fieldsPath["ctx"], logMsg)
		userCache.BuildString(f.fieldsPath["user"], logMsg)
		itemCache.BuildString(f.fieldsPath["item"], logMsg)

		msg, err := json.Marshal(logMsg)
		if err != nil {
			log.Errorf(env.Ctx(), "[FillDeliverLogByReflect] logMsg json err: %v", err)
		}

		kMsg := &kafka.ProducerMessage{Value: msg}
		ctx2, cancel := context.WithTimeout(context.Background(), time.Second*2)
		defer cancel()
		_ = f.kafka.AsyncSend(ctx2, kMsg)
	}

	return items, nil
}

func (f *deliverLogger) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User, _ macro.ItemList) (macro.ItemList, error) {
	return nil, errors.New("fallback not implemented")
}

package globalfeature

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/turbo/reflect_log"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type StRequestLog struct {
	kp         kafka.Producer
	fieldsPath map[string]map[string]string
}

func NewStRequestLog(kp kafka.Producer) (*StRequestLog, error) {
	logField := config.GetString("request_log_fields_path", "")
	fieldsPath := make(map[string]map[string]string)
	if err := json.Unmarshal([]byte(logField), &fieldsPath); err != nil {
		log.Errorf(context.Background(), "log config map json unmarshal failed, Error:%v\n", err)
		return nil, err
	}

	return &StRequestLog{
		kp:         kp,
		fieldsPath: fieldsPath,
	}, nil
}

func (r *StRequestLog) Prepare() error {
	return nil
}

func (r *StRequestLog) Destroy() error {
	return nil
}

func (r *StRequestLog) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	logMsg := make(map[string]string, 256)
	ctxCache := reflect_log.NewReflectCache(ctx)
	ctxCache.BuildString(r.fieldsPath["ctx"], logMsg)

	logStr, err := json.Marshal(logMsg)
	if err != nil {
		log.Errorf(env.Ctx(), "[GenerateRequestLogErr] err: %+v", err)
		return err
	}

	zlCtx, _ := model.GetContext(ctx)
	channel := zlCtx.Channel.ID
	platform := model.GetUserOS(zlCtx.Request)

	statsd.Increment(fmt.Sprintf("content_deliver_assigner.request.zone.%d.platform.%d.count", model.ZoneID, platform))
	statsd.Increment(fmt.Sprintf("content_deliver_assigner.channel.request.10005.%d.platform.%d.count", channel, platform))

	msg := &kafka.ProducerMessage{Value: logStr}
	ctx2, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()
	return r.kp.AsyncSend(ctx2, msg)
}

func (r *StRequestLog) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

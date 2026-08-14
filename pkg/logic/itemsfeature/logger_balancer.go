package itemsfeature

import (
	"hash/fnv"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type loggerBalancer struct {
	splitPercent  uint32
	defaultLogger common.ItemsFeature
	logger2       common.ItemsFeature
	logger3       common.ItemsFeature
}

func NewLoggerBalancer(splitPercent uint32, defaultLogger, logger2, logger3 common.ItemsFeature) *loggerBalancer {
	return &loggerBalancer{
		splitPercent:  splitPercent,
		defaultLogger: defaultLogger,
		logger2:       logger2,
		logger3:       logger3,
	}
}

func (b *loggerBalancer) Prepare() error { return nil }
func (b *loggerBalancer) Destroy() error { return nil }

func (b *loggerBalancer) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	zlCtx, _ := model.GetContext(ctx)
	requestID := zlCtx.Feature.GetZleague().GetRequestId()

	hashInstance := fnv.New32a()
	_, err := hashInstance.Write([]byte(requestID))
	if err != nil {
		return b.defaultLogger.Process(env, ctx, user, items)
	}
	tail := hashInstance.Sum32() % 100
	if tail < b.splitPercent {
		return b.logger2.Process(env, ctx, user, items)
	} else if tail < b.splitPercent*2 {
		return b.logger3.Process(env, ctx, user, items)
	}
	return b.defaultLogger.Process(env, ctx, user, items)
}

func (b *loggerBalancer) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemList) error {
	return nil
}

package recall

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type telemetryRecaller struct {
	src common.Recall
}

func NewTelemetryRecaller(src common.Recall) *telemetryRecaller {
	return &telemetryRecaller{src: src}
}

func (r telemetryRecaller) Prepare() error { return nil }
func (r telemetryRecaller) Destroy() error { return nil }

func (r telemetryRecaller) Process(env *macro.Env, ctx *macro.Context, user *macro.User) (macro.RecallType, macro.ItemList, error) {
	recallType, items, err := r.src.Process(env, ctx, user)
	if err != nil {
		return recallType, items, err
	}

	c, _ := model.GetContext(ctx)
	count := int64(len(items))
	for name, value := range ctx.AbParams() {
		statsd.TimeInMilliseconds(metricsName(recallType, name, value, c.Channel.ID), float64(count))
	}
	return recallType, items, nil
}

func metricsName(recallType macro.RecallType, expName, expValue string, channel int64) string {
	return strings.Join([]string{
		metrics.Prefix,
		"recall", recallType.String(),
		"ab", expName, expValue,
		"channel", strconv.FormatInt(channel, 10),
		"time",
	}, ".")
}

func (r telemetryRecaller) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) (macro.RecallType, macro.ItemList, error) {
	return r.src.Fallback(env, ctx, user)
}

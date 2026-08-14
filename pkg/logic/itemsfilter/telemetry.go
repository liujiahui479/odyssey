package itemsfilter

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common"
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type telemetryFilter struct {
	src  common.ItemsFilter
	name string
}

func NewTelemetryFilter(src common.ItemsFilter, name string) *telemetryFilter {
	return &telemetryFilter{
		src:  src,
		name: name,
	}
}

func (f telemetryFilter) Prepare() error { return nil }
func (f telemetryFilter) Destroy() error { return nil }

func (f telemetryFilter) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) (macro.ItemList, error) {
	before := len(items)

	beforeCreativeIDs := make([]int64, 0, len(items))
	for _, item := range items {
		if item.CreativeID() == 0 {
			continue
		}
		beforeCreativeIDs = append(beforeCreativeIDs, item.CreativeID())
	}

	items, err := f.src.Process(env, ctx, user, items)
	if err != nil {
		return items, err
	}

	afterCreativeIDs := make([]int64, 0, len(items))
	for _, item := range items {
		afterCreativeIDs = append(afterCreativeIDs, item.CreativeID())
	}

	c, _ := model.GetContext(ctx)
	_ = ants.Submit(func() {
		f.creativeFilter(beforeCreativeIDs, afterCreativeIDs, c.Channel.ID)
	})

	after := len(items)

	for name, value := range ctx.AbParams() {
		statsd.TimeInMilliseconds(metricsName(f.name, "after", name, value, c.Channel.ID), float64(after))
		statsd.TimeInMilliseconds(metricsName(f.name, "filtered", name, value, c.Channel.ID), float64(before-after))
	}

	return items, nil
}

func (f telemetryFilter) creativeFilter(beforeCreativeIDs, afterCreativeIDs []int64, channelID int64) {
	for _, creativeID := range beforeCreativeIDs {
		if !slices.Contains(afterCreativeIDs, creativeID) {
			statsd.Increment(fmt.Sprintf("zplus-odyssey.filter.channel.%d.%s.%d.count", channelID, f.name, creativeID))
		}
	}
}

func metricsName(filter, stage, expName, expValue string, channel int64) string {
	return strings.Join([]string{
		metrics.Prefix,
		"filter", filter, stage,
		"ab", expName, expValue,
		"channel", strconv.FormatInt(channel, 10),
		"time",
	}, ".")
}

func (f telemetryFilter) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) (macro.ItemList, error) {
	return f.src.Fallback(env, ctx, user, items)
}

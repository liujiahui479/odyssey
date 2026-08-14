package itemsfilter

import (
	"math"
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type pluginClick struct {
	r map[int64]int64
}

func NewPluginClick(rateMap map[int64]int64) *pluginClick {
	return &pluginClick{r: rateMap}
}

func (b *pluginClick) Prepare() error { return nil }
func (b *pluginClick) Destroy() error { return nil }

func (b *pluginClick) getThreshold(id int64) float64 {
	switch b.r[id%20] {
	case 1:
		return 0.4
	case 2:
		return 0.8
	default:
		return math.MaxFloat64
	}
}

func (b *pluginClick) getPluginClickRate(r map[string]string) float64 {
	zm, ok1 := r["zm_plugin_click"]
	zplus, ok2 := r["zhi_plugin_click"]
	if !ok1 || !ok2 {
		return 0.0
	}
	zmClickCnt, err1 := strconv.Atoi(zm)
	zplusClickCnt, err2 := strconv.Atoi(zplus)
	if err1 != nil || err2 != nil {
		return 0.0
	}

	if zplusClickCnt == 0 {
		return 0.0
	}
	return float64(zmClickCnt) / float64(zplusClickCnt)
}

func (b *pluginClick) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		i, _ := model.GetItemContext(item)
		th := b.getThreshold(item.ContentID())
		rate := b.getPluginClickRate(i.CreativeMeta.RealTimeStats)
		if rate < th {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *pluginClick) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

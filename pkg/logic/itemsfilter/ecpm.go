package itemsfilter

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ecpmLow struct {
	kv db.KV[int64, model.ECPMThreshold]
}

func NewECPMLow(kv db.KV[int64, model.ECPMThreshold]) (*ecpmLow, error) {
	return &ecpmLow{
		kv: kv,
	}, nil
}

func (b *ecpmLow) Prepare() error { return nil }
func (b *ecpmLow) Destroy() error { return nil }

func (b *ecpmLow) Process(
	env *macro.Env,
	ctx *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	zlCtx, _ := model.GetContext(ctx)
	t, err := b.kv.Get(env.Ctx(), zlCtx.Channel.ID)
	if err != nil || t.Tail20 == 0 || t.Tail30 == 0 || t.Tail40 == 0 || t.Tail50 == 0 {
		statsd.Increment(fmt.Sprintf("ecpm.query.%d.error.count", zlCtx.Channel.ID))
		return items, nil
	}

	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		ab := item.CreativeID() % 50
		if ab < 5 || ab > 8 {
			res = append(res, item)
			continue
		}

		ic, _ := model.GetItemContext(item)
		if b.ecpmOK(ic, t, ab) {
			res = append(res, item)
		} else {
			statsd.Increment(fmt.Sprintf("ecpm.filter.%d.%d.count", ab, zlCtx.Channel.ID))
		}
		statsd.Increment(fmt.Sprintf("ecpm.filter_sum.%d.%d.count", ab, zlCtx.Channel.ID))
	}

	return res, nil
}

func (b *ecpmLow) ecpmOK(i *model.ItemContext, t model.ECPMThreshold, ab int64) bool {
	switch ab {
	case 5:
		return i.ECPM > t.Tail20
	case 6:
		return i.ECPM > t.Tail30
	case 7:
		return i.ECPM > t.Tail40
	case 8:
		return i.ECPM > t.Tail50
	}
	return false
}

func (b *ecpmLow) Fallback(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

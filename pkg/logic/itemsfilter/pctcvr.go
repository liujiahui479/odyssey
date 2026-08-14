package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/pctcvrdb"
)

type pctcvrLow struct {
	kv db.KV[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold]
}

func NewPCtCVRLow(kv db.KV[pctcvrdb.Key, pctcvrdb.PCtCvrThreshold]) (*pctcvrLow, error) {
	return &pctcvrLow{
		kv: kv,
	}, nil
}

func (b *pctcvrLow) Prepare() error { return nil }
func (b *pctcvrLow) Destroy() error { return nil }

func (b *pctcvrLow) Process(_ *macro.Env, _ *macro.Context, _ *macro.User, items macro.ItemList) (macro.ItemList, error) {
	return items, nil

}

func (b *pctcvrLow) Fallback(
	_ *macro.Env,
	_ *macro.Context,
	_ *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

package recall

import (
	"time"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"
)

type allRecaller struct {
	recallKV db.KV[string, macro.ItemList]
}

func NewAll(rkv db.KV[string, macro.ItemList]) (*allRecaller, error) {
	return &allRecaller{recallKV: rkv}, nil
}

func (r *allRecaller) Prepare() error { return nil }

func (r *allRecaller) Destroy() error { return nil }

func (r *allRecaller) Process(env *macro.Env, _ *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	now := time.Now()
	date := now.Format(dateFormat)
	result, err := r.recallKV.Get(env.Ctx(), date)
	if err != nil {
		return macro.RecallType_AllRecall, nil, err
	}
	return macro.RecallType_AllRecall, result, nil
}

func (r *allRecaller) Fallback(_ *macro.Env, _ *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_AllRecall, macro.ItemList{}, nil
}

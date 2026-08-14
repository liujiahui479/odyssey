package globalfeature

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"
)

type searchQuerySeg struct {
	kv db.KV[string, []string]
}

func NewSearchQuerySeg(kv db.KV[string, []string]) *searchQuerySeg {
	return &searchQuerySeg{
		kv: kv,
	}
}

func (f *searchQuerySeg) Prepare() error { return nil }
func (f *searchQuerySeg) Destroy() error { return nil }

func (f *searchQuerySeg) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	query := ctx.QueryInfo().Query
	val, err := f.kv.Get(env.Ctx(), query)
	if err != nil {
		return fmt.Errorf("get query %s embedding error: %w", query, err)
	}
	ctx.SetSegmentQuery(val)
	return nil
}

func (f *searchQuerySeg) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

package globalfeature

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type searchQueryToEmb struct {
	kv db.KV[string, []float64]
}

func NewSearchQueryToEmb(kv db.KV[string, []float64]) *searchQueryToEmb {
	return &searchQueryToEmb{
		kv: kv,
	}
}

func (f *searchQueryToEmb) Prepare() error { return nil }
func (f *searchQueryToEmb) Destroy() error { return nil }

func (f *searchQueryToEmb) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	query := ctx.QueryInfo().Query
	val, err := f.kv.Get(env.Ctx(), query)
	if err != nil {
		return fmt.Errorf("get query %s embedding error: %w", query, err)
	}
	ctx.QueryInfo().BertEmbedding_128d = val
	zlUser, ok := model.GetUser(user)
	if ok {
		embFloat32 := []float32{}
		for _, v := range val {
			embFloat32 = append(embFloat32, float32(v))
		}
		queryFeat := &feature.Query{
			Query:            query,
			EmbeddingDim_128: &common.Vector{Values: embFloat32},
		}
		zlUser.Feature.Query = queryFeat
	}
	return nil
}

func (f *searchQueryToEmb) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

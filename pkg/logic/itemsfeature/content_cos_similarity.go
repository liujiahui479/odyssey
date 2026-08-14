package itemsfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service/nlpservice"
)

type contentCosSimilarity struct {
	nlp *nlpservice.NLPlocalservice
	kv  db.KV[string, []string]
}

func NewContentCosSimilarity(client *nlpservice.NLPlocalservice, kv db.KV[string, []string]) *contentCosSimilarity {
	return &contentCosSimilarity{
		nlp: client,
		kv:  kv,
	}
}

func (f *contentCosSimilarity) Prepare() error { return nil }
func (f *contentCosSimilarity) Destroy() error { return nil }

func (f *contentCosSimilarity) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	querySeg := ctx.SegmentQuery()
	items.MapList(func(il macro.ItemList) {
		for _, item := range il {
			cp := model.GetCP(item)
			titleSeg, err := f.kv.Get(env.Ctx(), cp.CI.Title)
			if err != nil {
				continue
			}
			itemContext, _ := model.GetItemContext(item)
			itemContext.CosSim, itemContext.QueryRecall = f.nlp.CosSimAndRecall(querySeg, titleSeg)
		}
	}, 5)
	return nil
}

func (f *contentCosSimilarity) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

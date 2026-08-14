package itemsfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/contentdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type contentScoreStat struct {
	kv db.KV[contentdb.Key, *model.ScoreStats]
}

func NewContentScoreStat(kv db.KV[contentdb.Key, *model.ScoreStats]) *contentScoreStat {
	return &contentScoreStat{kv: kv}
}

func (f *contentScoreStat) Prepare() error { return nil }
func (f *contentScoreStat) Destroy() error { return nil }

func (f *contentScoreStat) Process(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	for _, item := range items {
		contentID := item.ContentID()
		if contentID == 0 {
			continue
		}
		key := contentdb.Key{Type: item.ContentType(), ID: item.ContentID()}
		scoreStat, err := f.kv.Get(env.Ctx(), key)
		if err != nil {
			log.Errorf(env.Ctx(), "get content %+v score stat error:%v", key, err)
			continue
		}
		itemContext, _ := model.GetItemContext(item)
		itemContext.PcvrStat = scoreStat
	}
	return nil
}

func (f *contentScoreStat) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User, items macro.ItemList) error {
	return nil
}

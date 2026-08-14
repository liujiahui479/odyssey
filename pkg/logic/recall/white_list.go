package recall

import (
	"errors"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type whiteListRecaller struct {
	recallKV db.KV[string, macro.ItemList]
}

func NewWhiteListRecaller(rkv db.KV[string, macro.ItemList]) (*whiteListRecaller, error) {
	return &whiteListRecaller{recallKV: rkv}, nil
}

func (wl *whiteListRecaller) Process(env *macro.Env, ctx *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	c, _ := model.GetContext(ctx)
	whiteListToken := model.GetExtraValue(c.Request, "prior_recall_tag", "")
	channel := model.GetExtraValue(c.Request, "channel_id", "")
	posID := model.GetExtraValue(c.Request, "posid", "")
	if channel != "" {
		whiteListToken = fmt.Sprintf("%s,%s", whiteListToken, channel)
	}
	if posID != "" {
		whiteListToken = fmt.Sprintf("%s,%s%s", whiteListToken, channel, posID)
	}
	tokens := strings.Split(whiteListToken, ",")
	var items []*macro.Item
	for _, token := range tokens {
		if result, err := wl.recallKV.Get(env.Ctx(), token); err == nil {
			items = append(items, result...)
		}
	}
	return macro.RecallType_WhiteList, items, nil
}

func (wl *whiteListRecaller) Prepare() error { return nil }
func (wl *whiteListRecaller) Destroy() error { return nil }

func (wl *whiteListRecaller) Fallback(*macro.Env, *macro.Context, *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_TagFollow, nil, errors.New("fallback not implemented")
}

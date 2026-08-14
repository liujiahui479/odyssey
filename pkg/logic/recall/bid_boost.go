package recall

import (
	"errors"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type bidBoostRecaller struct {
	recallKV  db.KV[string, macro.ItemList]
	crowdPack []string
}

func NewBidBoostRecaller(rkv db.KV[string, macro.ItemList], crowdPackIDs string) (*bidBoostRecaller, error) {
	return &bidBoostRecaller{
		recallKV:  rkv,
		crowdPack: strings.Split(crowdPackIDs, ","),
	}, nil
}

func (wl *bidBoostRecaller) Process(env *macro.Env, ctx *macro.Context, _ *macro.User) (macro.RecallType, macro.ItemList, error) {
	c, _ := model.GetContext(ctx)
	bidBoostToken := model.GetExtraValue(c.Request, "bid_boost_recall_tag", "")
	tokens := strings.Split(bidBoostToken, ",")
	items := make(macro.ItemList, 0)
	for _, token := range tokens {
		newBidBoost := false
		if listContains(wl.crowdPack, token) {
			newBidBoost = true
		}
		if result, err := wl.recallKV.Get(env.Ctx(), token); err == nil {
			if newBidBoost {
				for _, item := range result {
					item.SetBootFactor(1.0)
				}
			}
			items = append(items, result...)
		}
	}
	return macro.RecallType_Bid, items, nil
}

func (wl *bidBoostRecaller) Prepare() error { return nil }
func (wl *bidBoostRecaller) Destroy() error { return nil }

func (wl *bidBoostRecaller) Fallback(*macro.Env, *macro.Context, *macro.User) (macro.RecallType, macro.ItemList, error) {
	return macro.RecallType_Bid, nil, errors.New("fallback not implemented")
}

func listContains(left []string, right string) bool {
	if left == nil || right == "" {
		return false
	}
	for _, l := range left {
		if l == right {
			return true
		}
	}
	return false
}

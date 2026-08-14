package globalfeature

import (
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type crowdFeat struct {
	uf db.KV[int64, []int64]
}

func NewCrowdFeat(kv db.KV[int64, []int64]) (*crowdFeat, error) {
	return &crowdFeat{
		uf: kv,
	}, nil
}

func (b *crowdFeat) Prepare() error { return nil }
func (b *crowdFeat) Destroy() error { return nil }

func (b *crowdFeat) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	u, _ := model.GetUser(user)
	id := user.MemberID()
	if id == 0 {
		id = u.OneID
	}

	val, err := b.uf.Get(env.Ctx(), id)
	if err != nil {
		return err
	}

	if len(val) == 0 {
		return nil
	}

	crowds := make(map[string]bool, len(val))
	for _, c := range val {
		crowds[strconv.FormatInt(c, 10)] = true
	}
	user.SetCrowds(crowds)
	return nil
}

func (b *crowdFeat) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

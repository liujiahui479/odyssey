package globalfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	fSU "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type userSpamActionStats struct {
	lc db.KV[int64, *fSU.SpamActionStats]
}

func NewUserSpamActionStats(kv db.KV[int64, *fSU.SpamActionStats]) (*userSpamActionStats, error) {
	return &userSpamActionStats{
		lc: kv,
	}, nil
}

func (b *userSpamActionStats) Prepare() error { return nil }
func (b *userSpamActionStats) Destroy() error { return nil }

func (b *userSpamActionStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	u, _ := model.GetUser(user)
	val, err := b.lc.Get(env.Ctx(), u.OneID)
	if err != nil {
		return err
	}

	u.Feature.ZleagueUser.UserSpamActionStats = val
	return nil
}

func (b *userSpamActionStats) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

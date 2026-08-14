package globalfeature

import (
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/actionstatsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type actionStats struct {
	as db.KV[actionstatsdb.Key, *fSC.ActionStats]
}

func NewActionStats(kv db.KV[actionstatsdb.Key, *fSC.ActionStats]) (*actionStats, error) {
	return &actionStats{
		as: kv,
	}, nil
}

func (b *actionStats) Prepare() error { return nil }
func (b *actionStats) Destroy() error { return nil }

func (b *actionStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	c, _ := model.GetContext(ctx)
	u, _ := model.GetUser(user)

	val, err := b.as.Get(env.Ctx(), actionstatsdb.Key{
		ChannelID:     strconv.FormatInt(c.Channel.ID, 10),
		ChannelUserID: u.Feature.ZleagueUser.ChannelUserId,
	})
	if err != nil {
		return err
	}
	u.Feature.ZleagueUser.UserActionStats = val
	return nil
}

func (b *actionStats) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

package globalfeature

import (
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	fSU "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/lastcontentsdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type lastContents struct {
	lc db.KV[lastcontentsdb.Key, *fSU.UserLastContents]
}

func NewLastContents(kv db.KV[lastcontentsdb.Key, *fSU.UserLastContents]) (*lastContents, error) {
	return &lastContents{
		lc: kv,
	}, nil
}

func (b *lastContents) Prepare() error { return nil }
func (b *lastContents) Destroy() error { return nil }

func (b *lastContents) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	c, _ := model.GetContext(ctx)
	u, _ := model.GetUser(user)

	val, err := b.lc.Get(env.Ctx(), lastcontentsdb.Key{
		ChannelID:     strconv.FormatInt(c.Channel.ID, 10),
		ChannelUserID: u.Feature.ZleagueUser.ChannelUserId,
	})
	if err != nil {
		return err
	}

	u.Feature.ZleagueUser.UserLastContents = val
	return nil
}

func (b *lastContents) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

package globalfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type deviceChannelActionStats struct {
	lc db.KV[string, []*fSC.ChannelActionStats]
}

func NewDeviceChannelActionStats(kv db.KV[string, []*fSC.ChannelActionStats]) (*deviceChannelActionStats, error) {
	return &deviceChannelActionStats{
		lc: kv,
	}, nil
}

func (b *deviceChannelActionStats) Prepare() error { return nil }
func (b *deviceChannelActionStats) Destroy() error { return nil }

func (b *deviceChannelActionStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	c, _ := model.GetContext(ctx)
	u, _ := model.GetUser(user)
	val, err := b.lc.Get(env.Ctx(), c.DeviceID)
	if err != nil {
		return err
	}
	u.Feature.ZleagueUser.UserSpamStat.DeviceChannelSpamStats = val
	return nil
}

func (b *deviceChannelActionStats) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

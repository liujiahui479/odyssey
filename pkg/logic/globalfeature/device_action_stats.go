package globalfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	fSC "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type deviceActionStats struct {
	lc db.KV[string, *fSC.ActionStats]
}

func NewDeviceActionStats(kv db.KV[string, *fSC.ActionStats]) (*deviceActionStats, error) {
	return &deviceActionStats{
		lc: kv,
	}, nil
}

func (b *deviceActionStats) Prepare() error { return nil }
func (b *deviceActionStats) Destroy() error { return nil }

func (b *deviceActionStats) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	c, _ := model.GetContext(ctx)
	u, _ := model.GetUser(user)
	val, err := b.lc.Get(env.Ctx(), c.DeviceID)
	if err != nil {
		return err
	}
	u.Feature.ZleagueUser.UserSpamStat.DeviceSpamActionStats = val
	return nil
}

func (b *deviceActionStats) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

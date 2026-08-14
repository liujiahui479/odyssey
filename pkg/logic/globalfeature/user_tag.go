package globalfeature

import (
	"strconv"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/tagdb"
)

type userTagFeature struct {
	uf db.KV[int64, *tagdb.UserTagProfile]
}

func NewUserTagFeat(kv db.KV[int64, *tagdb.UserTagProfile]) (*userTagFeature, error) {
	return &userTagFeature{
		uf: kv,
	}, nil
}

func (b *userTagFeature) Prepare() error { return nil }
func (b *userTagFeature) Destroy() error { return nil }

func (b *userTagFeature) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	if user.MemberID() == 0 {
		return nil
	}

	val, err := b.uf.Get(env.Ctx(), user.MemberID())
	if err != nil {
		return err
	}

	user.SetAge(val.Age)
	user.SetGender(val.Gender)
	if val.LiveCity != 0 {
		user.SetLiveArea(strconv.FormatInt(val.LiveCity, 10))
	}
	return nil
}

func (b *userTagFeature) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

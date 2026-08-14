package globalfeature

import (
	"bytes"
	"encoding/json"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/dmpdb"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type userFeat struct {
	uf db.KV[dmpdb.Key, *dmp_user_thrift.UserProfile]
}

func NewUserFeat(kv db.KV[dmpdb.Key, *dmp_user_thrift.UserProfile]) (*userFeat, error) {
	return &userFeat{
		uf: kv,
	}, nil
}

func (b *userFeat) Prepare() error { return nil }
func (b *userFeat) Destroy() error { return nil }

func (b *userFeat) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	u, _ := model.GetUser(user)

	if user.MemberID() != 0 || u.OneID == 0 {
		return nil
	}

	val, err := b.uf.Get(env.Ctx(), dmpdb.Key{
		OneID:  u.OneID,
		Gender: user.Gender(),
		Age:    user.Age(),
	})
	if err != nil {
		return err
	}

	if val.IsSetGender() {
		user.SetGender(int64(val.GetGender()))
	}

	if val.IsSetAge() {
		user.SetAge(int64(val.GetAge()))
	}

	return nil
}

func (b *userFeat) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

func Print(v interface{}) string {
	b, _ := json.Marshal(v)
	var out bytes.Buffer
	_ = json.Indent(&out, b, "", "    ")
	return out.String()
}

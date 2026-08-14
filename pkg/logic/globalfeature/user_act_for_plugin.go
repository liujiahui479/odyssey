package globalfeature

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type userActForPlugin struct {
	clickContentKV db.KV[int64, map[string]struct{}]
	clickPluginKV  db.KV[int64, map[string]struct{}]
	convPluginKV   db.KV[int64, map[string]struct{}]
}

func NewUserActForPlugin(clickContentKV, clickPluginKV, convPluginKV db.KV[int64, map[string]struct{}]) *userActForPlugin {
	return &userActForPlugin{
		clickContentKV: clickContentKV,
		clickPluginKV:  clickPluginKV,
		convPluginKV:   convPluginKV,
	}
}

func (f *userActForPlugin) Prepare() error { return nil }
func (f *userActForPlugin) Destroy() error { return nil }

func (f *userActForPlugin) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	if loginUserID := user.MemberID(); loginUserID > 0 {
		u, ok := model.GetUser(user)
		if !ok {
			return nil
		}
		if clickContent, err := f.clickContentKV.Get(env.Ctx(), loginUserID); err == nil {
			u.ClickContent = clickContent
		}
	}
	return nil
}

func (f *userActForPlugin) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

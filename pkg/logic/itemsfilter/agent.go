package itemsfilter

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/byteconv"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type agent struct {
	blacklist map[int64]struct{}
}

func NewAgent() (*agent, error) {
	var list []int64
	if err := json.Unmarshal(byteconv.StringToBytes(config.GetString("inside_agent", "[]")), &list); err != nil {
		return nil, err
	}

	res := make(map[int64]struct{}, len(list))
	for _, a := range list {
		res[a] = struct{}{}
	}

	return &agent{
		blacklist: res,
	}, nil
}

func (b *agent) Prepare() error { return nil }
func (b *agent) Destroy() error { return nil }

func (b *agent) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	res := make(macro.ItemList, 0, len(items))
	for _, item := range items {
		cp := model.GetCP(item)
		if _, ok := b.blacklist[cp.PI.AgentID]; !ok {
			res = append(res, item)
		}
	}
	return res, nil
}

func (b *agent) Fallback(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) (macro.ItemList, error) {
	return items, nil
}

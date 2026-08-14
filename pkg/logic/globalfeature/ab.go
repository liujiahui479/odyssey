package globalfeature

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/data/zlab-go/client"
	abmodel "git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type ExpGroup struct {
	Scene string
	Name  string
}

type abtest struct {
	clients []*client.ZlabClient
	groups  []ExpGroup
	channel map[int64]string
}

func NewABTest(groups []ExpGroup) (*abtest, error) {
	clients := make([]*client.ZlabClient, 0, len(groups))
	for _, group := range groups {
		cli, err := client.NewClient(group.Scene, client.AutoExposure(true))
		if err != nil {
			return nil, fmt.Errorf("failed to create ab client: %w", err)
		}
		clients = append(clients, cli)
	}

	chl := make(map[int64]string, 1024)
	info := config.GetString("ab_zhimeng_channel", "")
	if err := json.Unmarshal([]byte(info), &chl); err != nil {
		log.Errorf(context.Background(), "log config map json unmarshal failed, Error:%v\n", err)
	}

	return &abtest{
		clients: clients,
		groups:  groups,
		channel: chl,
	}, nil
}

func (b *abtest) Prepare() error { return nil }
func (b *abtest) Destroy() error { return nil }

func (b *abtest) Process(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	userContext := &abmodel.UserContext{
		ClientID:     user.ClientID(),
		MemberID:     uint64(user.MemberID()),
		MemberHashID: user.MemberHashID(),
	}

	experiments := make(map[string]string, len(b.groups)+1)

	for i, cli := range b.clients {
		group := b.groups[i]

		value := cli.GetParam(userContext, group.Name, "0")

		experiments[group.Name] = value

		b.telemetry(group.Scene, group.Name, value)
	}

	experiments["zm_channel"] = b.abChannel(ctx)

	ctx.SetAbParams(experiments)

	return nil
}

func (b *abtest) abChannel(ctx *macro.Context) string {
	ctxReq, _ := model.GetContext(ctx)
	if v, ok := b.channel[ctxReq.Channel.ID]; ok {
		return v
	}
	return "0"
}

func (b *abtest) telemetry(scene, name, value string) {
	_name := strings.Join([]string{metrics.Prefix, "ab", scene, name, value}, ".")
	statsd.Increment(_name)
}

func (b *abtest) Fallback(env *macro.Env, ctx *macro.Context, user *macro.User) error {
	return nil
}

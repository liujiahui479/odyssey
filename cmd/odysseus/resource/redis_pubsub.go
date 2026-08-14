package resource

import (
	"context"

	"git.in.zhihu.com/go/base/zae"
	"github.com/go-redis/redis/v8"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

func (r *Resource) GetPubsubRedis(name string) (*redis.PubSub, error) {
	pubsub, ok := r.PubSub[name]
	if ok {
		return pubsub, nil
	}
	opt, ok := lo.Find(r.options.PubSub, func(opt options.Resource[options.PubSubRedis]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}

	var err error
	pubsub, err = r.NewPubsubRedis(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.PubSub[name] = pubsub
	return pubsub, nil
}

func (r *Resource) NewPubsubRedis(res options.Resource[options.PubSubRedis]) (*redis.PubSub, error) {
	opt := res.Options
	master, err := zae.DiscoveryDependentOne(zae.ResourceRWRedis, opt.App, opt.Name, "primary")
	if err == nil {
		pswd, _ := master.User.Password()
		client := redis.NewClient(&redis.Options{
			Addr:     master.Host,
			Password: pswd,
		})
		return client.Subscribe(context.Background(), opt.Channel), nil
	}
	return nil, err
}

package resource

import (
	"errors"

	"github.com/go-redis/redis/v8"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

func (r *Resource) GetRedis(name string) (redis.Cmdable, error) {
	redis, ok := r.Redis[name]
	if ok {
		return redis, nil
	}
	opt, ok := lo.Find(r.options.Redis, func(opt options.Resource[options.Redis]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	redis, err = r.NewRedis(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Redis[name] = redis
	return redis, nil
}

func (r *Resource) NewRedis(res options.Resource[options.Redis]) (redis.Cmdable, error) {
	switch res.Driver {
	case "v8":
		return options.NewRedisClient(res.Options)
	case "mock":
		return nil, errors.New("not implemented")
	}
	return nil, unknownDriverError(res.Driver)
}

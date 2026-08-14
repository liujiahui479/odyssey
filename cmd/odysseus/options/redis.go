package options

import (
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
)

type Redis struct {
	Name string `validate:"required"`
	App  string
}

func NewRedisClient(opt Redis) (redis.Client, error) {
	o := &redis.Options{
		Name:        opt.Name,
		ReadTimeout: time.Second,
	}
	pool, err := redis.DiscoveryDependentWithOptions(opt.App, opt.Name, o)
	if err != nil {
		return nil, fmt.Errorf("create redis pool: %w", err)
	}
	return redis.NewRWClient(pool), nil
}

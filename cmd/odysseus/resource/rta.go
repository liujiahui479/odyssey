package resource

import (
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/db/rtadb"
)

func (r *Resource) GetRtaConfigCache(name string) (*rtadb.RtaConfigCache, error) {
	cache, ok := r.RtaConfigCache[name]
	if ok {
		return cache, nil
	}
	opt, ok := lo.Find(r.options.RtaConfigKV, func(opt options.Resource[options.KV]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	cache, err = r.NewRtaConfigCache(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.RtaConfigCache[name] = cache
	return cache, nil
}

func (r *Resource) NewRtaConfigCache(res options.Resource[options.KV]) (*rtadb.RtaConfigCache, error) {
	opt := res.Options
	db, err := r.GetDatabase(opt.Mysql)
	if err != nil {
		return nil, createResourceError(res.Name, err)
	}
	return rtadb.NewRtaConfigCache(rtadb.NewRTAInfoDao(db), opt.Interval)
}

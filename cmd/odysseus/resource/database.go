package resource

import (
	tgorm "git.in.zhihu.com/go/base/telemetry/integrations/gorm"
	"git.in.zhihu.com/go/base/zae"
	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

func (r *Resource) GetDatabase(name string) (*gorm.DB, error) {
	db, ok := r.Database[name]
	if ok {
		return db, nil
	}
	opt, ok := lo.Find(r.options.Database, func(opt options.Resource[options.Database]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	db, err = r.NewDatabase(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Database[name] = db
	return db, nil
}

func (r *Resource) NewDatabase(res options.Resource[options.Database]) (*gorm.DB, error) {
	opt := res.Options
	switch res.Driver {
	case "gorm":
		logLevelOpt := tgorm.LogLevel(logger.Error)
		if master, err := zae.DiscoveryDependentOne(zae.ResourceMySQL, opt.App, opt.Name, "master"); err == nil {
			return tgorm.OpenWithDSN(master.String(), []string{}, logLevelOpt)
		}
	default:
		return nil, unknownDriverError(res.Driver)
	}
	return nil, unknownDriverError(res.Driver)
}

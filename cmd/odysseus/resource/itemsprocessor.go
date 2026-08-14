package resource

import (
	"git.in.zhihu.com/ad-engine/framework/common"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsfeature/bidlogic"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsprocessor"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/logic/itemsprocessor/filllogic"
)

func (r *Resource) GetItemsProcessor(name string) (common.ItemsProcessor, error) {
	itemsProcessor, ok := r.ItemsProcessor[name]
	if ok {
		return itemsProcessor, nil
	}
	opt, ok := lo.Find(r.options.ItemsProcessor, func(opt options.Resource[options.ItemsProcessor]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	itemsProcessor, err = r.NewItemsProcessor(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.ItemsProcessor[name] = itemsProcessor
	return itemsProcessor, nil
}

func (r *Resource) NewItemsProcessor(res options.Resource[options.ItemsProcessor]) (common.ItemsProcessor, error) {
	opt := res.Options
	switch res.Driver {
	case "fill":
		producer, err := r.GetKafkaProducer(opt.Kafka)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return filllogic.NewFiller(opt.Track, producer, opt.VirtualZone, opt.Dev)
	case "deliver-log":
		producer, err := r.GetKafkaProducer(opt.Kafka)
		if err != nil {
			return nil, createResourceError(res.Name, err)
		}
		return itemsprocessor.NewDeliverLogger(producer, opt.VirtualZone, opt.Dev)
	case "creative-bid":
		return bidlogic.NewCreativeBid(), nil
	default:
		return nil, unknownDriverError(res.Driver)
	}
}

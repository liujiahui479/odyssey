package resource

import (
	"git.in.zhihu.com/go/base/kafka"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
)

func (r *Resource) GetKafkaProducer(name string) (kafka.Producer, error) {
	producer, ok := r.Kafka[name]
	if ok {
		return producer, nil
	}
	opt, ok := lo.Find(r.options.Kafka, func(opt options.Resource[options.KafkaProducer]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	producer, err = r.NewKafkaProducer(opt)
	if err != nil {
		return nil, createResourceError(name, err)
	}
	r.Kafka[name] = producer
	return producer, nil
}

func (r *Resource) NewKafkaProducer(res options.Resource[options.KafkaProducer]) (kafka.Producer, error) {
	switch res.Driver {
	case "kafka":
		return options.NewProducer(res.Options.Topic)
	default:
		return nil, unknownDriverError(res.Driver)
	}
}

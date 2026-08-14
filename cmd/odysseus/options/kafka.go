package options

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/kafka"
	"github.com/faceair/sarama"
)

type KafkaProducer struct {
	Topic string `validate:"required"`
}

func NewProducer(topic string) (kafka.Producer, error) {
	discovery := kafka.NewDiscovery()
	opt := kafka.DefaultProducerOptions()
	opt.Producer.Compression = sarama.CompressionSnappy
	producer, err := discovery.ProducerWithOptions(context.Background(), topic, opt)
	if err != nil {
		return nil, fmt.Errorf("discovery.ProducerWithOptions: %w", err)
	}
	return producer, nil
}

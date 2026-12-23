package bootstrap

import (
	"remath/config"

	"github.com/segmentio/kafka-go"
)

func InitConsumer(cfg config.Config) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{cfg.KafkaAddr},
		Topic:       cfg.KafkaTopic,
		GroupID:     "delivery-service",
		StartOffset: kafka.FirstOffset,
	})
}
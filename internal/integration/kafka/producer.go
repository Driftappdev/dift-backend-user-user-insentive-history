package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

func SendToDLQ(brokers []string, topic string, payload []byte) error {
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers: brokers,
		Topic:   topic,
	})
	defer w.Close()

	return w.WriteMessages(
		context.Background(),
		kafka.Message{Value: payload},
	)
}

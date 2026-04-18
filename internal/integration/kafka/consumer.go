package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string, groupID, topic string) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			GroupID: groupID,
			Topic:   topic,
		}),
	}
}

func (c *Consumer) Consume(handler func(ctx context.Context, payload []byte) error) {
	for {
		msg, err := c.reader.ReadMessage(context.Background())
		if err != nil {
			log.Println("kafka read error:", err)
			continue
		}
		if err := handler(context.Background(), msg.Value); err != nil {
			log.Println("handler error:", err)
		}
	}
}

func (c *Consumer) Close() {
	c.reader.Close()
}

package eventing

import (
	"context"
	"fmt"
	"hash/fnv"
	"time"

	"dift_userinfo_go/user-incentive-history-service/internal/servicecore/queue"
)

type ReliableConsumer struct {
	inbox *queue.Inbox
	dlq   *queue.DLQ
}

func NewReliableConsumer() (*ReliableConsumer, error) {
	inbox := queue.NewInbox(queue.InboxConfig{DedupeEnabled: true, DefaultMaxAttempts: 3, Log: newQueueLogger("user-incentive-history.consumer")})
	dlq, err := queue.NewDLQ(queue.DLQConfig{Storage: queue.NewInMemoryDLQStorage(), Log: newQueueLogger("user-incentive-history.consumer.dlq"), DefaultTTL: 24 * time.Hour, PoisonThreshold: 3, ReplayInbox: inbox})
	if err != nil {
		return nil, err
	}
	return &ReliableConsumer{inbox: inbox, dlq: dlq}, nil
}

func (c *ReliableConsumer) Wrap(ctx context.Context, topic string, handler func(context.Context, []byte) error) func(context.Context, []byte) error {
	return func(callCtx context.Context, payload []byte) error {
		msg := &queue.Message{ID: buildMessageID(topic, payload), SenderID: "kafka", Topic: topic, Priority: queue.PriorityHigh, Body: append([]byte(nil), payload...), MaxAttempts: 3, Timestamp: time.Now().UTC()}
		if err := c.inbox.Submit(msg); err != nil {
			return err
		}
		queued, err := c.inbox.Consume(callCtx)
		if err != nil {
			return err
		}
		queued.Attempts++
		err = handler(callCtx, queued.Body)
		if err != nil && queued.Attempts >= queued.MaxAttempts {
			_ = c.dlq.Send(ctx, queued, err)
			return nil
		}
		return err
	}
}

func buildMessageID(topic string, payload []byte) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(topic))
	_, _ = h.Write(payload)
	return fmt.Sprintf("%x", h.Sum64())
}

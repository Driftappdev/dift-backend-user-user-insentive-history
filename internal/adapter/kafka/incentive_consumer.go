package kafka

import (
	"context"

	"dift_userinfo_go/user-incentive-history-service/internal/dto"
	"dift_userinfo_go/user-incentive-history-service/internal/service"
)

type IncentiveConsumer struct {
	svc service.IncentiveService
}

func NewIncentiveConsumer(svc service.IncentiveService) *IncentiveConsumer {
	return &IncentiveConsumer{svc: svc}
}

// Handle Kafka event
func (c *IncentiveConsumer) Handle(ctx context.Context, payload []byte) error {
	event, err := dto.IncentiveEventFromPayload(payload)
	if err != nil {
		return err
	}
	return c.svc.AddEvent(ctx, event)
}

//go:build ignore

package dto

import (
	"time"

	incentivePb "user-incentive-history/proto/pb/incentive"
	orderPb "user-order-history/proto/pb/order_history"
	transPb "user-transaction-history/proto/pb/transaction_history"
	tripPb "user-trip-history/proto/pb/trip_history"

	"dift_userinfo_go/user-incentive-history-service/internal/model"

	"google.golang.org/protobuf/proto"
)

// Kafka payload -> IncentiveEvent
func IncentiveEventFromPayload(payload []byte) (model.UserIncentiveEvent, error) {
	var pbEvent incentivePb.IncentiveEvent
	if err := proto.Unmarshal(payload, &pbEvent); err != nil {
		return model.UserIncentiveEvent{}, err
	}
	return IncentiveEventFromPB(&pbEvent), nil
}

func IncentiveEventFromPB(pbEvent *incentivePb.IncentiveEvent) model.UserIncentiveEvent {
	return model.UserIncentiveEvent{
		ID:          pbEvent.Id,
		UserID:      pbEvent.UserId,
		Type:        model.IncentiveType(pbEvent.Type),
		Source:      pbEvent.Source,
		Points:      int(pbEvent.Points),
		ReferenceID: pbEvent.ReferenceId,
		Metadata:    pbEvent.Metadata,
		OccurredAt:  time.Unix(pbEvent.OccurredAt, 0),
		CreatedAt:   time.Unix(pbEvent.CreatedAt, 0),
	}
}

// Mapping จาก order event -> IncentiveEvent
func IncentiveEventFromOrder(order *orderPb.OrderEvent) model.UserIncentiveEvent {
	points := CalculatePointsFromOrder(order.Amount)
	return model.UserIncentiveEvent{
		ID:          generateUUID(),
		UserID:      order.UserId,
		Type:        model.SpendingPoints,
		Source:      "order-history",
		Points:      points,
		ReferenceID: order.OrderId,
		Metadata:    order.ServiceType,
		OccurredAt:  time.Unix(order.CreatedAt, 0),
		CreatedAt:   time.Now(),
	}
}

// Mapping จาก transaction event -> IncentiveEvent
func IncentiveEventFromTransaction(tx *transPb.TransactionEvent) model.UserIncentiveEvent {
	points := CalculatePointsFromTransaction(tx.Amount)
	return model.UserIncentiveEvent{
		ID:          generateUUID(),
		UserID:      tx.UserId,
		Type:        model.SpendingPoints,
		Source:      "transaction-history",
		Points:      points,
		ReferenceID: tx.TransactionId,
		Metadata:    tx.SourceService,
		OccurredAt:  time.Unix(tx.OccurredAt, 0),
		CreatedAt:   time.Now(),
	}
}

// Mapping จาก trip event -> IncentiveEvent
func IncentiveEventFromTrip(trip *tripPb.TripEvent) model.UserIncentiveEvent {
	points := CalculatePointsFromTrip(trip.Fare)
	return model.UserIncentiveEvent{
		ID:          generateUUID(),
		UserID:      trip.UserId,
		Type:        model.TravelPoints,
		Source:      "trip-history",
		Points:      points,
		ReferenceID: trip.TripId,
		Metadata:    trip.Status,
		OccurredAt:  time.Unix(trip.StartTime, 0),
		CreatedAt:   time.Now(),
	}
}

package dto

import (
	"encoding/json"
	"time"

	"dift_userinfo_go/user-incentive-history-service/internal/model"
	pb "dift_userinfo_go/user-incentive-history-service/proto/pb"
)

func IncentiveEventFromPayload(payload []byte) (model.UserIncentiveEvent, error) {
	var pbEvent pb.IncentiveEvent
	if err := json.Unmarshal(payload, &pbEvent); err != nil {
		return model.UserIncentiveEvent{}, err
	}
	return IncentiveEventFromPB(&pbEvent), nil
}

func IncentiveEventFromPB(pbEvent *pb.IncentiveEvent) model.UserIncentiveEvent {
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

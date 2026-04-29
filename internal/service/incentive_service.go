package service

import (
	"context"
	"time"

	port "dift_userinfo_go/user-incentive-history-service/internal/interface"
	"dift_userinfo_go/user-incentive-history-service/internal/model"

	"github.com/google/uuid"
)

type IncentiveService interface {
	AddEvent(ctx context.Context, e model.UserIncentiveEvent) error
	CalculateAndAddEvent(ctx context.Context, userID, source, referenceID string, points int, eventType model.IncentiveType, metadata string) error
	GetUserEvents(ctx context.Context, userID string, limit int) ([]model.UserIncentiveEvent, error)
}

type incentiveService struct {
	repo port.IncentiveRepository
}

func NewIncentiveService(repo port.IncentiveRepository) IncentiveService {
	return &incentiveService{repo: repo}
}

func (s *incentiveService) AddEvent(ctx context.Context, e model.UserIncentiveEvent) error {
	return s.repo.Insert(e)
}

// เพิ่ม event ใหม่จาก source อื่น
func (s *incentiveService) CalculateAndAddEvent(ctx context.Context, userID, source, referenceID string, points int, eventType model.IncentiveType, metadata string) error {
	event := model.UserIncentiveEvent{
		ID:          uuid.New().String(),
		UserID:      userID,
		Type:        eventType,
		Source:      source,
		Points:      points,
		ReferenceID: referenceID,
		Metadata:    metadata,
		OccurredAt:  time.Now(),
		CreatedAt:   time.Now(),
	}
	return s.repo.Insert(event)
}

func (s *incentiveService) GetUserEvents(ctx context.Context, userID string, limit int) ([]model.UserIncentiveEvent, error) {
	return s.repo.GetByUser(userID, limit)
}

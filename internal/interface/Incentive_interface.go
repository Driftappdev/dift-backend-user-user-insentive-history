package port

import "dift_userinfo_go/user-incentive-history-service/internal/model"

type IncentiveRepository interface {
	Insert(event model.UserIncentiveEvent) error
	GetByUser(userID string, limit int) ([]model.UserIncentiveEvent, error)
}

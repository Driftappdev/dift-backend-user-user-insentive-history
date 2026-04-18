package model

import "time"

type IncentiveType string

const (
	SpendingPoints IncentiveType = "SPENDING_POINTS"
	TravelPoints   IncentiveType = "TRAVEL_POINTS"
	RewardUsage    IncentiveType = "REWARD_USAGE"
)

type UserIncentiveEvent struct {
	ID          string
	UserID      string
	Type        IncentiveType
	Source      string
	Points      int
	ReferenceID string
	Metadata    string
	OccurredAt  time.Time
	CreatedAt   time.Time
}

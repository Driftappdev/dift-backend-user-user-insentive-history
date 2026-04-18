package pb

type IncentiveEvent struct {
	Id          string
	UserId      string
	Type        string
	Source      string
	Points      int32
	ReferenceId string
	Metadata    string
	OccurredAt  int64
	CreatedAt   int64
}

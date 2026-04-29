package incentive

type IncentiveRecord struct {
	Id          string `json:"id"`
	Type        string `json:"type"`
	Source      string `json:"source"`
	Points      int32  `json:"points"`
	ReferenceId string `json:"reference_id"`
	Metadata    string `json:"metadata"`
	OccurredAt  int64  `json:"occurred_at"`
	CreatedAt   int64  `json:"created_at"`
}

type IncentiveHistoryResponse struct {
	Items []IncentiveRecord `json:"items"`
}

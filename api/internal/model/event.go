package model

type Event struct {
	EventID     string  `json:"event_id"`
	DeveloperID string  `json:"developer_id"`
	Tool        string  `json:"tool"`
	Quantity    float64 `json:"quantity"`
	CostUSD     float64 `json:"cost_usd"`
	Timestamp   string  `json:"timestamp"`
}

package model

type Json struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type StatsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int64 `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

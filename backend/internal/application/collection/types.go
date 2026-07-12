package collection

import "time"

// Stats 概览统计数据
type Stats struct {
	TodayNewsCount     int        `json:"today_news_count"`
	TodayProjectsCount int        `json:"today_projects_count"`
	TotalNewsCount     int64      `json:"total_news_count"`
	TotalProjectsCount int64      `json:"total_projects_count"`
	LastCollectTime    *time.Time `json:"last_collect_time"`
	LastCollectStatus  string     `json:"last_collect_status"`
	LastCollectRunID   *int64     `json:"last_collect_run_id"`
	FailedSources      []string   `json:"failed_sources"`
	DisabledSources    []string   `json:"disabled_sources"`
}

// CollectionStatus 采集运行状态 DTO
type CollectionStatus struct {
	RunID       int64            `json:"run_id"`
	Status      string           `json:"status"`
	TriggerType string           `json:"trigger_type"`
	StartedAt   time.Time        `json:"started_at"`
	DurationMs  *int             `json:"duration_ms"`
	Sources     []SourceStatus   `json:"sources"`
}

// SourceStatus 各源采集状态 DTO
type SourceStatus struct {
	Source       string `json:"source"`
	Status       string `json:"status"`
	ItemCount    int    `json:"item_count"`
	ErrorMessage string `json:"error_message,omitempty"`
}

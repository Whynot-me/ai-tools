package collection

import "time"

// CollectionRun 采集运行记录实体
type CollectionRun struct {
	ID          int64
	TriggerType string // scheduled / manual
	Status      string // running / completed / failed / partial
	StartedAt   time.Time
	FinishedAt  *time.Time
	DurationMs  *int
	CreatedAt   time.Time
}

// SourceResult 各源采集结果值对象
type SourceResult struct {
	ID           int64
	RunID        int64
	Source       string
	Status       string // ok / failed / skipped
	ItemCount    int
	RawBytes     int
	ErrorMessage string
}

// CollectedArticle 采集器产出的原始文章数据（值对象）
type CollectedArticle struct {
	Title       string
	Summary     string
	Source      string
	SourceName  string
	SourceID    string
	URL         string
	ExternalID  string
	PublishedAt time.Time
}

// CollectedProject 采集器产出的原始项目数据（值对象）
type CollectedProject struct {
	Name        string
	Description string
	URL         string
	Language    string
	Stars       int
	StarsToday  int
	Forks       int
	Topics      []string
}

package brief

import (
	"context"
	"time"
)

// BriefStatus 简报状态
type BriefStatus string

const (
	BriefStatusGenerating BriefStatus = "generating"
	BriefStatusSucceeded  BriefStatus = "succeeded"
	BriefStatusFailed     BriefStatus = "failed"
)

// Brief 每日简报实体
type Brief struct {
	ID           int64       `json:"id"`
	Date         string      `json:"date"` // YYYY-MM-DD
	Content      string      `json:"content"`
	Status       BriefStatus `json:"status"`
	LLMProvider  string      `json:"llm_provider,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
	GeneratedAt  *time.Time  `json:"generated_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// BriefRepository 简报仓储接口
type BriefRepository interface {
	FindByDate(ctx context.Context, date string) (*Brief, error)
	FindToday(ctx context.Context, today string) (*Brief, error)
	List(ctx context.Context, page, pageSize int) ([]*Brief, int64, error)
	Upsert(ctx context.Context, b *Brief) error
	UpdateStatus(ctx context.Context, b *Brief) error
}

// BriefGenerator 简报生成器端口（application 层依赖此接口）
type BriefGenerator interface {
	Generate(ctx context.Context, prompt string) (string, string, error) // returns content, provider, error
}

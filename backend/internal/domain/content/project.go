package content

import (
	"context"
	"time"
)

// Project GitHub 项目实体
type Project struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Language    string    `json:"language"`
	Stars       int       `json:"stars"`
	StarsToday  int       `json:"stars_today"`
	Forks       int       `json:"forks"`
	Topics      []string  `json:"topics,omitempty"`
	CollectedAt time.Time `json:"collected_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProjectRepository 仓储接口
type ProjectRepository interface {
	FindByID(ctx context.Context, id int64) (*Project, error)
	List(ctx context.Context, page, pageSize int, language string, date string) ([]*Project, int64, error)
	ListLanguages(ctx context.Context) ([]string, error)
	BatchUpsert(ctx context.Context, projects []*Project) error
	IsEmpty(ctx context.Context) (bool, error)
	CountAll(ctx context.Context) (int64, error)
	CountCollectedToday(ctx context.Context) (int64, error)
	ListByDate(ctx context.Context, date string, limit int) ([]*Project, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) error
}

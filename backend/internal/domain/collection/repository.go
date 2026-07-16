package collection

import (
	"context"
	"time"
)

// RunRepository 采集运行仓储接口
type RunRepository interface {
	CreateRun(ctx context.Context, run *CollectionRun) error
	UpdateRun(ctx context.Context, run *CollectionRun) error
	AddSourceResult(ctx context.Context, result *SourceResult) error
	GetRun(ctx context.Context, runID int64) (*CollectionRun, error)
	GetLatestRun(ctx context.Context) (*CollectionRun, error)
	GetLatestSourceResults(ctx context.Context, runID int64) ([]*SourceResult, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) error
}

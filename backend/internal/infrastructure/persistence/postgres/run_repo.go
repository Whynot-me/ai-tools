package postgres

import (
	"context"
	"fmt"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"gorm.io/gorm"
)

type runRepo struct {
	db *gorm.DB
}

func NewRunRepo(db *gorm.DB) domainCollection.RunRepository {
	return &runRepo{db: db}
}

func (r *runRepo) CreateRun(ctx context.Context, run *domainCollection.CollectionRun) error {
	m := toCollectionRunModel(run)
	if err := ExtractDB(ctx, r.db).WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("创建采集记录失败: %w", err)
	}
	run.ID = m.ID
	run.CreatedAt = m.CreatedAt
	return nil
}

func (r *runRepo) UpdateRun(ctx context.Context, run *domainCollection.CollectionRun) error {
	m := toCollectionRunModel(run)
	if err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&collectionRunModel{}).Where("id = ?", run.ID).Updates(m).Error; err != nil {
		return fmt.Errorf("更新采集记录失败: %w", err)
	}
	return nil
}

func (r *runRepo) AddSourceResult(ctx context.Context, result *domainCollection.SourceResult) error {
	m := toSourceResultModel(result)
	if err := ExtractDB(ctx, r.db).WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("添加源采集结果失败: %w", err)
	}
	result.ID = m.ID
	return nil
}

func (r *runRepo) GetRun(ctx context.Context, runID int64) (*domainCollection.CollectionRun, error) {
	var m collectionRunModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).First(&m, runID).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询采集记录失败: %w", err)
	}
	return m.toDomain(), nil
}

func (r *runRepo) GetLatestRun(ctx context.Context) (*domainCollection.CollectionRun, error) {
	var m collectionRunModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).Order("id DESC").First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询最新采集记录失败: %w", err)
	}
	return m.toDomain(), nil
}

func (r *runRepo) GetLatestSourceResults(ctx context.Context, runID int64) ([]*domainCollection.SourceResult, error) {
	var models []sourceResultModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).Where("run_id = ?", runID).Order("id ASC").Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("查询源采集结果失败: %w", err)
	}
	result := make([]*domainCollection.SourceResult, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, nil
}

func (r *runRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Where("created_at < ?", cutoff).
		Delete(&collectionRunModel{}).Error
}

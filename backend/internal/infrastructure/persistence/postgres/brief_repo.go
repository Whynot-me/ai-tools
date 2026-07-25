package postgres

import (
	"context"
	"fmt"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// briefRepo 简报仓储实现
type briefRepo struct {
	db       *gorm.DB
	location *time.Location
}

func NewBriefRepo(db *gorm.DB, location *time.Location) domainBrief.BriefRepository {
	if location == nil {
		location = time.UTC
	}
	return &briefRepo{db: db, location: location}
}

func (r *briefRepo) FindByDate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	var m briefModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).Where("date = ?", date).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询简报失败: %w", err)
	}
	return m.toDomain(), nil
}

func (r *briefRepo) FindToday(ctx context.Context, today string) (*domainBrief.Brief, error) {
	return r.FindByDate(ctx, today)
}

func (r *briefRepo) List(ctx context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&briefModel{})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计简报数失败: %w", err)
	}

	offset := (page - 1) * pageSize
	var models []briefModel
	if err := query.Order("date DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("查询简报列表失败: %w", err)
	}

	result := make([]*domainBrief.Brief, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, total, nil
}

func (r *briefRepo) Upsert(ctx context.Context, b *domainBrief.Brief) error {
	m := toBriefModel(b)
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "date"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"content", "status", "llm_provider", "error_message", "generated_at", "updated_at",
			}),
		}).
		Create(m).Error
}

func (r *briefRepo) UpdateStatus(ctx context.Context, b *domainBrief.Brief) error {
	updates := map[string]interface{}{
		"status":        string(b.Status),
		"content":       b.Content,
		"llm_provider":  b.LLMProvider,
		"error_message": b.ErrorMessage,
		"generated_at":  b.GeneratedAt,
		"updated_at":    time.Now(),
	}
	return ExtractDB(ctx, r.db).WithContext(ctx).Model(&briefModel{}).
		Where("date = ?", b.Date).
		Updates(updates).Error
}

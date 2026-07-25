package postgres

import (
	"context"
	"fmt"
	"time"

	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type projectRepo struct {
	db       *gorm.DB
	location *time.Location
}

func NewProjectRepo(db *gorm.DB, location *time.Location) domainContent.ProjectRepository {
	if location == nil {
		location = time.UTC
	}
	return &projectRepo{db: db, location: location}
}

func (r *projectRepo) FindByID(ctx context.Context, id int64) (*domainContent.Project, error) {
	var m projectModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).First(&m, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询项目失败: %w", err)
	}
	return m.toDomain(), nil
}

func (r *projectRepo) List(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) {
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{})
	if language != "" {
		query = query.Where("language = ?", language)
	}
	if date != "" {
		query = query.Where("collected_at = ?", date)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计项目数失败: %w", err)
	}

	offset := (page - 1) * pageSize
	var models []projectModel
	if err := query.Order("stars DESC, collected_at DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("查询项目列表失败: %w", err)
	}

	result := make([]*domainContent.Project, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, total, nil
}

func (r *projectRepo) ListLanguages(ctx context.Context) ([]string, error) {
	var languages []string
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).
		Select("DISTINCT language").
		Where("language != '' AND language IS NOT NULL").
		Order("language ASC").
		Pluck("language", &languages).Error
	if err != nil {
		return nil, fmt.Errorf("查询语言列表失败: %w", err)
	}
	return languages, nil
}

func (r *projectRepo) BatchUpsert(ctx context.Context, projects []*domainContent.Project) error {
	if len(projects) == 0 {
		return nil
	}
	models := make([]projectModel, len(projects))
	for i, p := range projects {
		models[i] = *toProjectModel(p)
	}
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(&models, 100).Error
}

func (r *projectRepo) IsEmpty(ctx context.Context) (bool, error) {
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("检查项目表失败: %w", err)
	}
	return count == 0, nil
}

func (r *projectRepo) CountAll(ctx context.Context) (int64, error) {
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计项目总数失败: %w", err)
	}
	return count, nil
}

func (r *projectRepo) CountCollectedToday(ctx context.Context) (int64, error) {
	today := time.Now().In(r.location).Format("2006-01-02")
	start, end := dateRange(today, r.location)
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).
		Where("collected_at >= ? AND collected_at < ?", start, end).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计今日项目数失败: %w", err)
	}
	return count, nil
}

func (r *projectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	start, end := dateRange(date, r.location)
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).
		Where("collected_at >= ? AND collected_at < ?", start, end)

	var models []projectModel
	if err := query.Order("stars_today DESC, stars DESC").Limit(limit).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("按日期查询项目失败: %w", err)
	}

	result := make([]*domainContent.Project, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, nil
}

func (r *projectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Where("collected_at < ?", cutoff).
		Delete(&projectModel{}).Error
}

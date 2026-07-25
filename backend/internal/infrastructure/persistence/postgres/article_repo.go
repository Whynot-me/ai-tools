package postgres

import (
	"context"
	"fmt"
	"time"

	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type articleRepo struct {
	db       *gorm.DB
	location *time.Location
}

func NewArticleRepo(db *gorm.DB, location *time.Location) domainContent.ArticleRepository {
	if location == nil {
		location = time.UTC
	}
	return &articleRepo{db: db, location: location}
}

func (r *articleRepo) FindByID(ctx context.Context, id int64) (*domainContent.Article, error) {
	var m articleModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).First(&m, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询文章失败: %w", err)
	}
	return m.toDomain(), nil
}

func (r *articleRepo) List(ctx context.Context, page, pageSize int, source string) ([]*domainContent.Article, int64, error) {
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{})
	if source != "" {
		query = query.Where("source = ?", source)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计文章数失败: %w", err)
	}

	offset := (page - 1) * pageSize
	var models []articleModel
	if err := query.Order("published_at DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("查询文章列表失败: %w", err)
	}

	result := make([]*domainContent.Article, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, total, nil
}

func (r *articleRepo) BatchUpsert(ctx context.Context, articles []*domainContent.Article) error {
	if len(articles) == 0 {
		return nil
	}
	models := make([]articleModel, len(articles))
	for i, a := range articles {
		models[i] = *toArticleModel(a)
	}
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(&models, 100).Error
}

func (r *articleRepo) IsEmpty(ctx context.Context) (bool, error) {
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("检查文章表失败: %w", err)
	}
	return count == 0, nil
}

func (r *articleRepo) CountAll(ctx context.Context) (int64, error) {
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计文章总数失败: %w", err)
	}
	return count, nil
}

func (r *articleRepo) CountPublishedToday(ctx context.Context) (int64, error) {
	today := time.Now().In(r.location).Format("2006-01-02")
	start, end := dateRange(today, r.location)
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).
		Where("published_at >= ? AND published_at < ?", start, end).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计今日文章数失败: %w", err)
	}
	return count, nil
}

func (r *articleRepo) ListByDate(ctx context.Context, source string, date string, limit int) ([]*domainContent.Article, error) {
	start, end := dateRange(date, r.location)
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).
		Where("published_at >= ? AND published_at < ?", start, end)
	if source != "" {
		query = query.Where("source = ?", source)
	}

	var models []articleModel
	if err := query.Order("published_at DESC").Limit(limit).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("按日期查询文章失败: %w", err)
	}

	result := make([]*domainContent.Article, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, nil
}

func (r *articleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Where("published_at < ?", cutoff).
		Delete(&articleModel{}).Error
}

// dateRange 将 YYYY-MM-DD 字符串转为当天 00:00 ~ 次日 00:00 的时间范围（应用 cfg.Timezone）。
// 用范围查询替代 ::date = CURRENT_DATE，避免依赖数据库会话时区。
func dateRange(date string, loc *time.Location) (start, end time.Time) {
	start, _ = time.ParseInLocation("2006-01-02", date, loc)
	end = start.Add(24 * time.Hour)
	return
}

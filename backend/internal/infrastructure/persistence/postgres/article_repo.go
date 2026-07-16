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
	db *gorm.DB
}

func NewArticleRepo(db *gorm.DB) domainContent.ArticleRepository {
	return &articleRepo{db: db}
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
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).
		Where("published_at::date = CURRENT_DATE").Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计今日文章数失败: %w", err)
	}
	return count, nil
}

func (r *articleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Where("published_at < ?", cutoff).
		Delete(&articleModel{}).Error
}

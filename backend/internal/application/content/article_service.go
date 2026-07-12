package content

import (
	"context"
	"fmt"

	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

// ArticleService 文章应用服务
type ArticleService struct {
	repo domainContent.ArticleRepository
}

func NewArticleService(repo domainContent.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

// ListArticles 获取文章列表
func (s *ArticleService) ListArticles(ctx context.Context, page, pageSize int, source string) ([]*domainContent.Article, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.List(ctx, page, pageSize, source)
}

// GetArticle 获取文章详情
func (s *ArticleService) GetArticle(ctx context.Context, id int64) (*domainContent.Article, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid article id: %d", id)
	}
	return s.repo.FindByID(ctx, id)
}

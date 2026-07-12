package content

import (
	"context"
	"fmt"

	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

// ProjectService 项目应用服务
type ProjectService struct {
	repo domainContent.ProjectRepository
}

func NewProjectService(repo domainContent.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

// ListProjects 获取项目列表
func (s *ProjectService) ListProjects(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.List(ctx, page, pageSize, language, date)
}

// GetProject 获取项目详情
func (s *ProjectService) GetProject(ctx context.Context, id int64) (*domainContent.Project, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid project id: %d", id)
	}
	return s.repo.FindByID(ctx, id)
}

// ListLanguages 获取语言列表
func (s *ProjectService) ListLanguages(ctx context.Context) ([]string, error) {
	return s.repo.ListLanguages(ctx)
}

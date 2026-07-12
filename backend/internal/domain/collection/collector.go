package collection

import "context"

// ArticleCollector 采集器接口（由 infrastructure/collector 实现）
type ArticleCollector interface {
	FetchArticles(ctx context.Context) ([]CollectedArticle, error)
	Name() string
}

// ProjectCollector 采集器接口
type ProjectCollector interface {
	FetchProjects(ctx context.Context) ([]CollectedProject, error)
	Name() string
}

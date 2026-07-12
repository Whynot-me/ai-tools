package knowledge

import "context"

// Document 可检索文档
type Document struct {
	ID       int64
	Title    string
	Content  string
	Source   string // article / project / manual
	SourceID int64
}

// DocumentRepository 文档仓储接口（由 infrastructure/persistence 实现）
type DocumentRepository interface {
	Save(ctx context.Context, doc *Document) error
	FindByID(ctx context.Context, id int64) (*Document, error)
	Search(ctx context.Context, query string, limit int) ([]*Document, error)
}

// Retriever 向量检索接口（由 infrastructure/llm 实现）
type Retriever interface {
	Retrieve(ctx context.Context, query string, topK int) ([]*Document, error)
}

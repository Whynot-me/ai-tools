package collection

import "context"

// TransactionManager 事务管理器端口（由 infrastructure/persistence 实现）
type TransactionManager interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

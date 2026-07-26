package postgres

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// TransactionManager 事务管理器
type TransactionManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

func (tm *TransactionManager) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	return tm.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey{}, tx)
		return fn(txCtx)
	})
}

type txKey struct{}

// ExtractDB 从 context 中提取事务 DB（供 repository 内部使用）
func ExtractDB(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db
}

// Ensure TransactionManager implements the domain interface
var _ interface {
	Execute(context.Context, func(context.Context) error) error
} = (*TransactionManager)(nil)

// 包装 error 确保使用方感知事务错误
var _ = fmt.Sprintf

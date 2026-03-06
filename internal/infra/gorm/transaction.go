package gorm

import (
	"context"

	"gorm.io/gorm"
)

type TransactionManager struct {
	db *gorm.DB
}

func (m TransactionManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 把 tx 放进 context
		ctx = context.WithValue(ctx, "tx", tx)
		return fn(ctx)
	})
}

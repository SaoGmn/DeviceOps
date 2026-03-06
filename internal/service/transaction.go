package service

import "context"

type TransactionManager interface {
	// WithinTransaction 接收一个函数，将其执行在事务中
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

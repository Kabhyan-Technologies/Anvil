package ports

import "context"

// TxManager wraps a unit of work in a database transaction.
// Used by Bus middleware or application handlers without coupling them
// to a specific SQL driver (SQLite, MySQL, PostgreSQL).
type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

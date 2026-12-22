// Package sql provides shared database/sql helpers implementing Project Anvil
// ports across SQLite, MySQL/MariaDB, and PostgreSQL without coupling the
// framework core to any single vendor driver.
package sql

import (
	"context"
	"database/sql"
	"fmt"
)

type txContextKey struct{}

// DBExecutor is satisfied by both *sql.DB and *sql.Tx.
type DBExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// TxManager implements ports.TxManager using Go's standard database/sql.
type TxManager struct {
	db *sql.DB
}

// NewTxManager creates a TxManager backed by db.
func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}

// Executor returns the active *sql.Tx stored in ctx if inside a transaction,
// otherwise the base *sql.DB. Repositories stay completely unaware of
// transaction orchestration.
func (m *TxManager) Executor(ctx context.Context) DBExecutor {
	if tx, ok := ctx.Value(txContextKey{}).(*sql.Tx); ok && tx != nil {
		return tx
	}
	return m.db
}

// WithinTransaction runs fn inside a database transaction. Nested calls reuse
// the existing transaction in ctx.
func (m *TxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txContextKey{}).(*sql.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sql tx: begin: %w", err)
	}

	txCtx := context.WithValue(ctx, txContextKey{}, tx)
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sql tx: commit: %w", err)
	}
	return nil
}

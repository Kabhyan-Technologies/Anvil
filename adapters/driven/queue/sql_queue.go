package queue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// SQLQueue is a database-backed implementation of ports.Queue designed for
// both VPS workers and Shared Hosting cron jobs (via WorkOnce).
type SQLQueue struct {
	db       *sql.DB
	mu       sync.RWMutex
	handlers map[string]ports.JobHandler
}

// NewSQLQueue creates a new database-backed queue adapter.
func NewSQLQueue(db *sql.DB) *SQLQueue {
	return &SQLQueue{
		db:       db,
		handlers: make(map[string]ports.JobHandler),
	}
}

// EnsureSchema creates the portable anvil_jobs table if it does not exist.
func (q *SQLQueue) EnsureSchema(ctx context.Context) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS anvil_jobs (
	id INTEGER PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	payload BLOB NOT NULL,
	created_at TIMESTAMP NOT NULL
);`
	_, err := q.db.ExecContext(ctx, ddl)
	return err
}

// Handle registers a handler for jobs with the given name.
func (q *SQLQueue) Handle(name string, fn ports.JobHandler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.handlers[name] = fn
}

// Enqueue persists a job into anvil_jobs for later execution.
func (q *SQLQueue) Enqueue(ctx context.Context, job ports.Job) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO anvil_jobs (name, payload, created_at) VALUES (?, ?, ?)`,
		job.Name, job.Payload, time.Now().UTC(),
	)
	return err
}

// WorkOnce dequeues and executes at most one pending job.
// Ideal for Shared Hosting cron jobs (e.g. "* * * * * ./app queue:work --once").
// Returns (false, nil) when the queue is empty.
func (q *SQLQueue) WorkOnce(ctx context.Context) (bool, error) {
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}

	var id int64
	var job ports.Job
	err = tx.QueryRowContext(ctx,
		`SELECT id, name, payload FROM anvil_jobs ORDER BY id ASC LIMIT 1`,
	).Scan(&id, &job.Name, &job.Payload)
	if err != nil {
		_ = tx.Rollback()
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	q.mu.RLock()
	fn, ok := q.handlers[job.Name]
	q.mu.RUnlock()
	if !ok {
		_ = tx.Rollback()
		return false, fmt.Errorf("sql queue: no handler registered for job %q", job.Name)
	}

	if err := fn(ctx, job); err != nil {
		_ = tx.Rollback()
		return false, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM anvil_jobs WHERE id = ?`, id); err != nil {
		_ = tx.Rollback()
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

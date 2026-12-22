// Package migrate provides a lightweight, dialect-friendly SQL migration
// runner compatible with SQLite, MySQL/MariaDB, and PostgreSQL.
package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"
)

// Migration describes a single ordered schema change.
type Migration struct {
	Version string
	Name    string
	Up      string
	Down    string
}

// Status reports whether a migration has been applied.
type Status struct {
	Version   string
	Name      string
	Applied   bool
	AppliedAt time.Time
}

// Migrator tracks and runs migrations using a portable schema_migrations table.
type Migrator struct {
	db         *sql.DB
	migrations []Migration
}

// New creates a Migrator with the provided migrations.
func New(db *sql.DB, migrations ...Migration) *Migrator {
	cp := append([]Migration(nil), migrations...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Version < cp[j].Version })
	return &Migrator{db: db, migrations: cp}
}

func (m *Migrator) ensureTable(ctx context.Context) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS anvil_migrations (
	version VARCHAR(64) PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	applied_at TIMESTAMP NOT NULL
);`
	_, err := m.db.ExecContext(ctx, ddl)
	return err
}

func (m *Migrator) applied(ctx context.Context) (map[string]time.Time, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT version, applied_at FROM anvil_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]time.Time)
	for rows.Next() {
		var version string
		var appliedAt time.Time
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return nil, err
		}
		out[version] = appliedAt
	}
	return out, rows.Err()
}

// Up applies all pending migrations in ascending version order.
func (m *Migrator) Up(ctx context.Context) (int, error) {
	if err := m.ensureTable(ctx); err != nil {
		return 0, fmt.Errorf("migrate: ensure table: %w", err)
	}
	done, err := m.applied(ctx)
	if err != nil {
		return 0, fmt.Errorf("migrate: read applied: %w", err)
	}

	count := 0
	for _, mig := range m.migrations {
		if _, ok := done[mig.Version]; ok {
			continue
		}
		tx, err := m.db.BeginTx(ctx, nil)
		if err != nil {
			return count, fmt.Errorf("migrate %s: begin: %w", mig.Version, err)
		}
		if _, err := tx.ExecContext(ctx, mig.Up); err != nil {
			_ = tx.Rollback()
			return count, fmt.Errorf("migrate %s (%s) up: %w", mig.Version, mig.Name, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO anvil_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
			mig.Version, mig.Name, time.Now().UTC(),
		); err != nil {
			_ = tx.Rollback()
			return count, fmt.Errorf("migrate %s record: %w", mig.Version, err)
		}
		if err := tx.Commit(); err != nil {
			return count, fmt.Errorf("migrate %s commit: %w", mig.Version, err)
		}
		count++
	}
	return count, nil
}

// Down rolls back the most recently applied migration.
func (m *Migrator) Down(ctx context.Context) (bool, error) {
	if err := m.ensureTable(ctx); err != nil {
		return false, fmt.Errorf("migrate: ensure table: %w", err)
	}
	done, err := m.applied(ctx)
	if err != nil {
		return false, fmt.Errorf("migrate: read applied: %w", err)
	}

	for i := len(m.migrations) - 1; i >= 0; i-- {
		mig := m.migrations[i]
		if _, ok := done[mig.Version]; !ok {
			continue
		}
		tx, err := m.db.BeginTx(ctx, nil)
		if err != nil {
			return false, fmt.Errorf("migrate %s: begin: %w", mig.Version, err)
		}
		if _, err := tx.ExecContext(ctx, mig.Down); err != nil {
			_ = tx.Rollback()
			return false, fmt.Errorf("migrate %s (%s) down: %w", mig.Version, mig.Name, err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM anvil_migrations WHERE version = ?`, mig.Version); err != nil {
			_ = tx.Rollback()
			return false, fmt.Errorf("migrate %s delete record: %w", mig.Version, err)
		}
		if err := tx.Commit(); err != nil {
			return false, fmt.Errorf("migrate %s commit: %w", mig.Version, err)
		}
		return true, nil
	}
	return false, nil
}

// Status returns the state of every registered migration.
func (m *Migrator) Status(ctx context.Context) ([]Status, error) {
	if err := m.ensureTable(ctx); err != nil {
		return nil, err
	}
	done, err := m.applied(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Status, 0, len(m.migrations))
	for _, mig := range m.migrations {
		t, ok := done[mig.Version]
		out = append(out, Status{
			Version:   mig.Version,
			Name:      mig.Name,
			Applied:   ok,
			AppliedAt: t,
		})
	}
	return out, nil
}

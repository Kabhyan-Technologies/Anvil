package sql

import (
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Dialect identifies the supported SQL database backend.
type Dialect string

const (
	DialectSQLite   Dialect = "sqlite"
	DialectMySQL    Dialect = "mysql"
	DialectPostgres Dialect = "postgres"
)

// Config holds portable database connection settings tuned to work
// identically on Shared Hosting (SQLite / MySQL) and VPS/Cloud (MySQL / Postgres).
type Config struct {
	Dialect         Dialect
	Host            string
	Port            int
	Database        string // File path for SQLite, database name for MySQL/Postgres
	Username        string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN builds a driver-specific Data Source Name string.
func (c Config) DSN() (string, error) {
	switch c.Dialect {
	case DialectSQLite:
		if strings.TrimSpace(c.Database) == "" {
			return "", fmt.Errorf("sql config: sqlite database path cannot be empty")
		}
		return c.Database, nil
	case DialectMySQL:
		host := c.Host
		if host == "" {
			host = "127.0.0.1"
		}
		port := c.Port
		if port == 0 {
			port = 3306
		}
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4",
			c.Username, c.Password, host, port, c.Database), nil
	case DialectPostgres:
		host := c.Host
		if host == "" {
			host = "127.0.0.1"
		}
		port := c.Port
		if port == 0 {
			port = 5432
		}
		ssl := c.SSLMode
		if ssl == "" {
			ssl = "disable"
		}
		u := &url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(c.Username, c.Password),
			Host:     fmt.Sprintf("%s:%d", host, port),
			Path:     c.Database,
			RawQuery: "sslmode=" + url.QueryEscape(ssl),
		}
		return u.String(), nil
	default:
		return "", fmt.Errorf("sql config: unsupported dialect %q", c.Dialect)
	}
}

// Open connects to an already-registered database/sql driver using Config
// and applies safe connection pool defaults.
func Open(driverName string, cfg Config) (*sql.DB, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("sql open (%s): %w", driverName, err)
	}

	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	} else if cfg.Dialect == DialectSQLite {
		db.SetMaxOpenConns(1) // Avoid SQLITE_BUSY under concurrent requests
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	return db, nil
}

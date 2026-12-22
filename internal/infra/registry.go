package infra

import (
	"context"
	"errors"
	"jade/internal/config"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
)

const (
	SQLiteKey = "sqlite"
)

func Registry(ctx context.Context, cfg *config.Config) (*Infra, error) {
	sqlite, err := NewSQLite(ctx, cfg.Paths.Database)
	if err != nil {
		return nil, err
	}

	infra := &Infra{}
	infra.Set(SQLiteKey, sqlite)

	return infra, nil
}

func NewSQLite(ctx context.Context, dbPath string) (*SQLite, error) {
	if dbPath == "" {
		return nil, errors.New("database path is required")
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0700); err != nil {
		return nil, err
	}

	db, err := sqlx.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	cleanup := func(err error) (*SQLite, error) {
		_ = db.Close()
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return cleanup(err)
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}

	for _, pragma := range pragmas {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			return cleanup(err)
		}
	}

	return &SQLite{db: db}, nil
}

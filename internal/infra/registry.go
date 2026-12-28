package infra

import (
	"context"
	"jade/internal/config"
	"jade/internal/logging"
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
		return nil, logging.Wrap("initialize SQLite", err)
	}

	infra := &Infra{}
	infra.Set(SQLiteKey, sqlite)

	return infra, nil
}

func NewSQLite(ctx context.Context, dbPath string) (*SQLite, error) {
	if dbPath == "" {
		return nil, logging.Errorf("database path is required")
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0700); err != nil {
		return nil, logging.Wrap("create database directory", err)
	}

	db, err := sqlx.Open("sqlite", dbPath)
	if err != nil {
		return nil, logging.Wrap("open SQLite database", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	cleanup := func(err error) (*SQLite, error) {
		_ = db.Close()
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return cleanup(logging.Wrap("ping SQLite database", err))
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}

	for _, pragma := range pragmas {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			return cleanup(logging.Wrap("configure SQLite", err))
		}
	}

	return &SQLite{db: db}, nil
}

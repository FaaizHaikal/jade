package infra

import (
	"context"
	"io"

	"github.com/jmoiron/sqlx"
)

type SQLite struct {
	db *sqlx.DB
}

var _ io.Closer = (*SQLite)(nil)
var _ HealthCheck = (*SQLite)(nil)

func (s *SQLite) HealthCheck(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *SQLite) DB() *sqlx.DB {
	return s.db
}

func (s *SQLite) Close() error {
	if s == nil || s.db == nil {
		return nil
	}

	return s.db.Close()
}

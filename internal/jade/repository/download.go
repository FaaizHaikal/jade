package repository

import (
	"context"
	"fmt"
	"jade/internal/constant"
	"jade/internal/jade/entity"
	"jade/internal/jade/request"
	"strings"

	"github.com/jmoiron/sqlx"
)

type DownloadRepository interface {
	GetDownloadList(ctx context.Context, req *request.ListQuery) ([]*entity.Download, int64, error)
}

var _ DownloadRepository = (*downloadRepository)(nil)

type downloadRepository struct {
	db *sqlx.DB
}

func NewDownloadRepository(db *sqlx.DB) DownloadRepository {
	return &downloadRepository{
		db: db,
	}
}

func (r *downloadRepository) GetDownloadList(ctx context.Context, req *request.ListQuery) ([]*entity.Download, int64, error) {
	where, whereArgs := parseListFilter(req)
	order := parseListOrder(req)

	var total int64
	countQuery := "SELECT COUNT(*) FROM downloads" + where
	if err := r.db.GetContext(ctx, &total, countQuery, whereArgs...); err != nil {
		return nil, 0, fmt.Errorf("failed to query count downloads: %w", err)
	}

	listQuery := "SELECT * FROM downloads" + where +
		" ORDER BY created_at " + order + " LIMIT ? OFFSET ?"
	listArgs := append(append([]any{}, whereArgs...), req.Size, (req.Page-1)*req.Size)

	downloads := make([]*entity.Download, 0)
	if err := r.db.SelectContext(ctx, &downloads, listQuery, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("failed to query list downloads: %w", err)
	}

	return downloads, total, nil
}

func parseListFilter(req *request.ListQuery) (string, []any) {
	conds := make([]string, 0, 3)
	args := make([]any, 0, 3)

	if fn := req.Filter["file_name"]; fn != "" {
		conds = append(conds, "file_name = ?")
		args = append(args, fn)
	}

	if status := constant.DownloadStatus(req.Filter["status"]); status.Valid() {
		conds = append(conds, "status = ?")
		args = append(args, string(status))
	}

	if category := constant.DownloadCategory(req.Filter["category"]); category.Valid() {
		conds = append(conds, "category = ?")
		args = append(args, string(category))
	}

	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func parseListOrder(req *request.ListQuery) string {
	if req.SortBy == constant.SortByEarliest {
		return "ASC"
	}
	return "DESC"
}

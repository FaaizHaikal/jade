package repository

import (
	"context"
	"fmt"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/dto/request"
	"jade/internal/logging"
	"strings"

	"github.com/jmoiron/sqlx"
)

type DownloadRepository interface {
	GetDownloadList(ctx context.Context, req *request.ListQuery) ([]*dao.Download, int64, error)
	GetDownloadsByStatus(ctx context.Context, statuses ...constant.DownloadStatus) ([]*dao.Download, error)
	GetDownload(ctx context.Context, id string) (*dao.Download, error)
	InsertHistory(ctx context.Context, d *dao.Download) error
	UpdateHistory(ctx context.Context, d *dao.Download) error
	DeleteHistory(ctx context.Context, id string) error
	InsertSegment(ctx context.Context, segments []*dao.DownloadSegment) error
	UpdateSegment(ctx context.Context, seg *dao.DownloadSegment) error
	DeleteSegments(ctx context.Context, downloadId string) error
	GetDownloadSegments(ctx context.Context, downloadId string) ([]*dao.DownloadSegment, error)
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

func (r *downloadRepository) GetDownloadList(ctx context.Context, req *request.ListQuery) ([]*dao.Download, int64, error) {
	where, whereArgs := parseListFilter(req)
	order := parseListOrder(req)

	var total int64
	countQuery := "SELECT COUNT(*) FROM downloads" + where
	if err := r.db.GetContext(ctx, &total, countQuery, whereArgs...); err != nil {
		return nil, 0, logging.Wrap("query download count", err)
	}

	listQuery := "SELECT * FROM downloads" + where +
		" ORDER BY created_at " + order + " LIMIT ? OFFSET ?"
	listArgs := append(append([]any{}, whereArgs...), req.Size, (req.Page-1)*req.Size)

	downloads := make([]*dao.Download, 0)
	if err := r.db.SelectContext(ctx, &downloads, listQuery, listArgs...); err != nil {
		return nil, 0, logging.Wrap("query download list", err)
	}

	return downloads, total, nil
}

func (r *downloadRepository) GetDownloadsByStatus(ctx context.Context, statuses ...constant.DownloadStatus) ([]*dao.Download, error) {
	if len(statuses) == 0 {
		return []*dao.Download{}, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(statuses)), ",")
	args := make([]any, len(statuses))
	for i, status := range statuses {
		args[i] = status
	}

	var downloads []*dao.Download
	query := "SELECT * FROM downloads WHERE status IN (" + placeholders + ")"
	if err := r.db.SelectContext(ctx, &downloads, query, args...); err != nil {
		return nil, logging.Wrap("query downloads by status", err)
	}
	return downloads, nil
}

func (r *downloadRepository) GetDownload(ctx context.Context, id string) (*dao.Download, error) {
	var download dao.Download
	if err := r.db.GetContext(ctx, &download, `SELECT * FROM downloads WHERE id = ?`, id); err != nil {
		return nil, logging.Wrap(fmt.Sprintf("get download %s", id), err)
	}
	return &download, nil
}

func (r *downloadRepository) InsertHistory(ctx context.Context, d *dao.Download) error {
	query := `
		INSERT INTO downloads (
			id, url, file_name, content_type, status, category,
			destination_path, temp_path, support_ranges, etag, last_error,
			created_at, completed_at, total_bytes, downloaded_bytes
		) VALUES (
			:id, :url, :file_name, :content_type, :status, :category,
			:destination_path, :temp_path, :support_ranges, :etag, :last_error,
			:created_at, :completed_at, :total_bytes, :downloaded_bytes
		)
	`
	if _, err := r.db.NamedExecContext(ctx, query, d); err != nil {
		return logging.Wrap("insert download", err)
	}
	return nil
}

func (r *downloadRepository) UpdateHistory(ctx context.Context, d *dao.Download) error {
	query := `
		UPDATE downloads SET
			status = :status,
			file_name = :file_name,
			category = :category,
			destination_path = :destination_path,
			temp_path = :temp_path,
			support_ranges = :support_ranges,
			etag = :etag,
			last_error = :last_error,
			completed_at = :completed_at,
			total_bytes = :total_bytes,
			downloaded_bytes = :downloaded_bytes
		WHERE id = :id
	`
	res, err := r.db.NamedExecContext(ctx, query, d)
	if err != nil {
		return logging.Wrap("update download", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return logging.Errorf("update download: no row with id %s", d.ID)
	}
	return nil
}

func (r *downloadRepository) DeleteHistory(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM downloads WHERE id = ?`, id)
	if err != nil {
		return logging.Wrap(fmt.Sprintf("delete download history %s", id), err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return logging.Errorf("delete download history: no row with id %s", id)
	}
	return nil
}

func (r *downloadRepository) InsertSegment(ctx context.Context, segments []*dao.DownloadSegment) error {
	if len(segments) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return logging.Wrap("begin download segment transaction", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO download_segments (
			download_id, segment_index, start_byte, end_byte,
			downloaded_bytes, status, last_error,
			created_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	for _, seg := range segments {
		if _, err := tx.ExecContext(ctx, query,
			seg.DownloadID, seg.Index, seg.StartByte, seg.EndByte,
			seg.DownloadedBytes, seg.Status, seg.LastError,
			seg.CreatedAt, seg.CompletedAt,
		); err != nil {
			return logging.Wrap(fmt.Sprintf("insert download segment %d", seg.Index), err)
		}
	}

	if err := tx.Commit(); err != nil {
		return logging.Wrap("commit download segment transaction", err)
	}
	return nil
}

func (r *downloadRepository) UpdateSegment(ctx context.Context, seg *dao.DownloadSegment) error {
	query := `
		UPDATE download_segments SET
			downloaded_bytes = ?,
			status = ?,
			last_error = ?,
			completed_at = ?
		WHERE download_id = ? AND segment_index = ?
	`
	if _, err := r.db.ExecContext(ctx, query,
		seg.DownloadedBytes, seg.Status, seg.LastError,
		seg.CompletedAt, seg.DownloadID, seg.Index,
	); err != nil {
		return logging.Wrap(fmt.Sprintf("update segment %s/%d", seg.DownloadID, seg.Index), err)
	}
	return nil
}

func (r *downloadRepository) DeleteSegments(ctx context.Context, downloadId string) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM download_segments WHERE download_id = ?`, downloadId); err != nil {
		return logging.Wrap(fmt.Sprintf("delete download segments %s", downloadId), err)
	}
	return nil
}

func (r *downloadRepository) GetDownloadSegments(ctx context.Context, downloadId string) ([]*dao.DownloadSegment, error) {
	query := `
		SELECT * FROM download_segments
		WHERE download_id = ?
	`
	segments := make([]*dao.DownloadSegment, 0)
	if err := r.db.SelectContext(ctx, &segments, query, downloadId); err != nil {
		return nil, logging.Wrap("query download segments", err)
	}

	return segments, nil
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

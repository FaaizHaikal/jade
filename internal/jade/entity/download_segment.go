package entity

import (
	"jade/internal/constant"
	"time"
)

type DownloadSegment struct {
	ID              int64                   `db:"id"`
	DownloadID      string                  `db:"download_id"`
	Index           int                     `db:"segment_index"`
	StartByte       int64                   `db:"start_byte"`
	EndByte         int64                   `db:"end_byte"`
	DownloadedBytes int64                   `db:"downloaded_bytes"`
	Status          constant.DownloadStatus `db:"status"`
	LastError       string                  `db:"last_error"`
	CreatedAt       time.Time               `db:"created_at"`
	CompletedAt     *time.Time              `db:"completed_at"`
}

package entity

import (
	"jade/internal/constant"
	"time"
)

type Download struct {
	ID              string                    `db:"id"`
	URL             string                    `db:"url"`
	FileName        string                    `db:"file_name"`
	ContentType     string                    `db:"content_type"`
	Status          constant.DownloadStatus   `db:"status"`
	Category        constant.DownloadCategory `db:"category"`
	DestinationPath string                    `db:"destination_path"`
	TempPath        string                    `db:"temp_path"`
	SupportsRanges  bool                      `db:"support_ranges"`
	ETag            string                    `db:"etag"`
	LastError       string                    `db:"last_error"`
	CreatedAt       time.Time                 `db:"created_at"`
	CompletedAt     *time.Time                `db:"completed_at"`
	TotalBytes      int64                     `db:"total_bytes"`
	DownloadedBytes int64                     `db:"downloaded_bytes"`
}

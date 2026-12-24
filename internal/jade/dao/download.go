package dao

import (
	"jade/internal/constant"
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
	CreatedAt       UnixMilliTime             `db:"created_at"`
	CompletedAt     NullUnixMilliTime         `db:"completed_at"`
	TotalBytes      int64                     `db:"total_bytes"`
	DownloadedBytes int64                     `db:"downloaded_bytes"`
}

type DownloadSegment struct {
	ID              int64                   `db:"id"`
	DownloadID      string                  `db:"download_id"`
	Index           int                     `db:"segment_index"`
	StartByte       int64                   `db:"start_byte"`
	EndByte         int64                   `db:"end_byte"`
	DownloadedBytes int64                   `db:"downloaded_bytes"`
	Status          constant.DownloadStatus `db:"status"`
	LastError       string                  `db:"last_error"`
	CreatedAt       UnixMilliTime           `db:"created_at"`
	CompletedAt     NullUnixMilliTime       `db:"completed_at"`
}

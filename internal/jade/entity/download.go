package entity

import (
	"jade/internal/constant"
	"time"
)

type Download struct {
	ID              string
	URL             string
	FileName        string
	ContentType     string
	Status          constant.DownloadStatus
	Category        constant.DownloadCategory
	DestinationPath string
	TempPath        string
	TotalBytes      int64
	DownloadedBytes int64
	ETag            string
	LastModified    string
	SupportsRanges  bool
	MaxConnections  int
	LastError       string
	CreatedAt       time.Time
	StartedAt       *time.Time
	CompletedAt     *time.Time
}

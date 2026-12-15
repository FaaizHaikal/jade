package entity

import (
	"jade/internal/constant"
	"time"
)

type DownloadSegment struct {
	ID              int64
	DownloadID      string
	Index           int
	StartByte       int64
	EndByte         int64
	DownloadedBytes int64
	Status          constant.SegmentStatus
	Attempts        int
	LastError       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CompletedAt     *time.Time
}

package response

import (
	"jade/internal/constant"
	"time"
)

type Download struct {
	ID              string                    `json:"id"`
	URL             string                    `json:"url"`
	FileName        string                    `json:"fileName"`
	Status          constant.DownloadStatus   `json:"status"`
	Category        constant.DownloadCategory `json:"category"`
	DestinationPath string                    `json:"destinationPath"`
	TempPath        string                    `json:"tempPath"`
	SupportsRanges  bool                      `json:"supportRanges"`
	ETag            string                    `json:"etag"`
	LastError       string                    `json:"lastError"`
	CreatedAt       time.Time                 `json:"createdAt"`
	CompletedAt     *time.Time                `json:"completedAt"`
	TotalBytes      int64                     `json:"totalBytes"`
	DownloadedBytes int64                     `json:"downloadedBytes"`
}

type ProbeMetadataResult struct {
	FileName        string                    `json:"fileName"`
	Category        constant.DownloadCategory `json:"category"`
	DestinationPath string                    `json:"destinationPath"`
	TotalBytes      int64                     `json:"totalBytes"`
}

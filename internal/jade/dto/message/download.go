package message

import "jade/internal/constant"

type ActiveDownload struct {
	ID              string                  `json:"id"`
	Speed           int64                   `json:"speed"`
	Status          constant.DownloadStatus `json:"status"`
	TotalBytes      int64                   `json:"totalBytes"`
	DownloadedBytes int64                   `json:"downloadedBytes"`
	LastError       string                  `json:"lastError"`
	SpeedUnit       constant.SpeedUnit      `json:"speedUnit"`
}

package entity

import (
	"jade/internal/constant"
	"time"
)

type Setting struct {
	Key       string
	Value     string
	UpdatedAt time.Time
}

type GeneralSetting struct {
	DownloadPath        string                       `json:"downloadPath"`
	AutoCategorize      bool                         `json:"autoCategorize"`
	LaunchOnStartup     bool                         `json:"launchOnStartup"`
	AfterDownloadAction constant.AfterDownloadAction `json:"afterDownloadAction"`
}

type NetworkSetting struct {
	MaxConcurrentDownloads int `json:"maxConcurrentDownloads"`
	MaxConnections         int `json:"maxConnections"`
	SpeedLimitBit          int `json:"SpeedLimitBit"`
}

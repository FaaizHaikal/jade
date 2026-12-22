package entity

import (
	"jade/internal/constant"
	"time"
)

type Setting struct {
	Key       string    `db:"key"`
	Value     []byte    `db:"value"`
	UpdatedAt time.Time `db:"updated_at"`
}

type AppSetting struct {
	General GeneralSetting
	Network NetworkSetting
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
	SpeedLimitBit          int `json:"speedLimitBit"`
}

func NewDefaultGeneralSetting() GeneralSetting {
	return GeneralSetting{
		DownloadPath:        "~/Downloads",
		AutoCategorize:      false,
		LaunchOnStartup:     true,
		AfterDownloadAction: constant.AfterDownloadActionShowNotification,
	}
}

func NewDefaultNetworkSetting() NetworkSetting {
	return NetworkSetting{
		MaxConcurrentDownloads: 1,
		MaxConnections:         8,
		SpeedLimitBit:          0,
	}
}

package dao

import (
	"jade/internal/constant"
	"os"
	"path/filepath"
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
	LaunchOnStartup     bool                         `json:"launchOnStartup"`
	AfterDownloadAction constant.AfterDownloadAction `json:"afterDownloadAction"`
	SpeedDisplayUnit    constant.SpeedUnit           `json:"speedDisplayUnit"`
}

type NetworkSetting struct {
	MaxConcurrentDownloads int                `json:"maxConcurrentDownloads"`
	MaxConnections         int                `json:"maxConnections"`
	SpeedLimitBit          int                `json:"speedLimitBit"` // per second
	SpeedLimitUnit         constant.SpeedUnit `json:"speedLimitUnit"`
}

func NewDefaultGeneralSetting() GeneralSetting {
	downloadPath := DownloadPath()
	return GeneralSetting{
		DownloadPath:        downloadPath,
		LaunchOnStartup:     true,
		AfterDownloadAction: constant.AfterDownloadActionShowNotification,
		SpeedDisplayUnit:    constant.SpeedUnitMegabytesPerSecond,
	}
}

func NewDefaultNetworkSetting() NetworkSetting {
	return NetworkSetting{
		MaxConcurrentDownloads: 1,
		MaxConnections:         8,
		SpeedLimitBit:          0,
		SpeedLimitUnit:         constant.SpeedUnitMegabytesPerSecond,
	}
}

func DownloadPath() string {
	home, err := os.UserHomeDir()
	if err == nil {
		return filepath.Join(home, "Downloads")
	}
	return filepath.Join("~", "Downloads")
}

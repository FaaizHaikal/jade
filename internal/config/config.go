package config

import (
	"jade/internal/constant"
	"log/slog"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	GeneralSetting GeneralSettingConfig `yaml:"setting.general"`
	NetworkSetting NetworkSettingConfig `yaml:"setting.network"`
}

type GeneralSettingConfig struct {
	DownloadPath        string                       `yaml:"download_path"`
	AutoCategorize      bool                         `yaml:"auto_categorize"`
	LaunchOnStartup     bool                         `yaml:"launch_on_startup"`
	AfterDownloadAction constant.AfterDownloadAction `yaml:"after_download_action"`
}

type NetworkSettingConfig struct {
	MaxConcurrentDownloads int `yaml:"max_concurrent_downloads"`
	MaxConnections         int `yaml:"max_connections"`
	SpeedLimitBit          int `yaml:"speed_limit_bit"`
}

func LoadConfig() (*Config, error) {
	f, err := os.ReadFile("../config.yaml")
	if err != nil {
		slog.Error("Failed to read config.yaml", "error", err.Error())
	}

	var config Config
	err = yaml.Unmarshal(f, &config)
	if err != nil {
		slog.Error("Failed to unmarshal config.yaml", "error", err.Error())
	}

	return &config, nil
}

func ApplyDefaults(config *Config) {
	if !config.GeneralSetting.AfterDownloadAction.Valid() {
		config.GeneralSetting.AfterDownloadAction = constant.AfterDownloadActionShowNotification
	}

	if config.NetworkSetting.MaxConcurrentDownloads <= 0 {
		config.NetworkSetting.MaxConcurrentDownloads = 1
	}

	if config.NetworkSetting.MaxConnections <= 0 {
		config.NetworkSetting.MaxConnections = 8
	}

	if config.NetworkSetting.SpeedLimitBit < 0 {
		config.NetworkSetting.SpeedLimitBit = 0
	}
}

package config

import (
	"path/filepath"

	"github.com/adrg/xdg"
)

type Paths struct {
	DataDir  string
	Database string
	LogFile  string
}

func NewPaths() Paths {
	dataDir := filepath.Join(xdg.DataHome, "jade")

	return Paths{
		DataDir:  dataDir,
		Database: filepath.Join(dataDir, "jade.db"),
		LogFile:  filepath.Join(dataDir, "logs", "jade.log"),
	}
}

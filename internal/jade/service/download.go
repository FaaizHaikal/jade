package service

import (
	"fmt"
	"jade/internal/jade/service/state"
	"net/http"
	"os"
)

type DownloadService struct {
	state       *state.State
	client      *http.Client
	downloadDir string
}

func NewDownloadService(state *state.State) (*DownloadService, error) {
	downloadPath, err := resolveDownloadPath(state.GetSetting().General.DownloadPath)
	if err != nil {
		return nil, fmt.Errorf("resolve download path: %w", err)
	}

	if err := os.MkdirAll(downloadPath, 0755); err != nil {
		return nil, fmt.Errorf("create download dir: %w", err)
	}

	return &DownloadService{
		state: state,
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 16,
				MaxConnsPerHost:     16,
				IdleConnTimeout:     DefaultTimeout,
			},
		},
		downloadDir: downloadPath,
	}, nil
}
func resolveDownloadPath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
	}

	return path, nil
}

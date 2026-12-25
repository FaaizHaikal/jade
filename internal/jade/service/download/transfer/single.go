package transfer

import (
	"context"
	"fmt"
	"io"
	"jade/internal/apperr"
	"jade/internal/jade/dao"
	"jade/internal/jade/repository"
	"jade/internal/jade/service/download"
	"net/http"
	"os"
)

var _ download.TransferStrategy = (*SingleTransfer)(nil)

type SingleTransfer struct {
	client      *http.Client
	repo        repository.DownloadRepository
	pw          download.ProgressWriter
	fileManager download.FileManager
}

func NewSingleTransfer(client *http.Client, repo repository.DownloadRepository, fileManager download.FileManager) *SingleTransfer {
	return &SingleTransfer{client: client, repo: repo, fileManager: fileManager}
}

func (t *SingleTransfer) Execute(ctx context.Context, req download.TransferRequest) error {
	resp := req.ProbeResponse
	defer resp.Body.Close()

	file, err := openSingleFile(req.Record, t.fileManager)
	if err != nil {
		return err
	}
	defer file.Close()

	req.Record.TempPath = file.Name()
	if err := t.repo.UpdateHistory(ctx, req.Record); err != nil {
		_ = os.Remove(file.Name())
		return fmt.Errorf("update temporary path: %w", err)
	}

	pw := download.NewProgressWriter(file, 0)
	pw.OnWrite = req.OnProgress

	_, err = io.Copy(pw, resp.Body)
	if err != nil {
		_ = os.Remove(file.Name())
		return fmt.Errorf("copy response body: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = os.Remove(file.Name())
		return fmt.Errorf("sync: %w", err)
	}
	return nil
}

func openSingleFile(record *dao.Download, fileManager download.FileManager) (*os.File, error) {
	if record.TempPath != "" {
		file, err := os.OpenFile(record.TempPath, os.O_WRONLY|os.O_TRUNC, 0644)
		if os.IsNotExist(err) {
			return nil, apperr.New(apperr.CodeTempFileMissing, fmt.Sprintf("temporary file missing for download %s", record.ID))
		}
		if err == nil {
			record.DownloadedBytes = 0
		}
		return file, err
	}
	return fileManager.Create(record.FileName, record.DestinationPath)
}

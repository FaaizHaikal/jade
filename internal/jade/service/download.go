package service

import (
	"context"
	"fmt"
	"io"
	"jade/internal/constant"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultTimeout          = time.Second * 30
	DefaultConnections      = int64(8)
	DefaultDownloadFileName = "download"
)

type DownloadService struct {
	client      *http.Client
	downloadDir string
}

func NewDownloadService() (*DownloadService, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}

	downloadDir := filepath.Join(homeDir, "Downloads")
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return nil, fmt.Errorf("create download dir: %w", err)
	}

	return &DownloadService{
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 16,
				MaxConnsPerHost:     16,
				IdleConnTimeout:     DefaultTimeout,
			},
		},
		downloadDir: downloadDir,
	}, nil
}

func (s *DownloadService) Download(rawUrl string) ([]byte, error) {
	parsedUrl, err := parseUrl(rawUrl)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resp, err := s.probeServer(ctx, parsedUrl.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusPartialContent:
		return s.segmentedDownloadStream(ctx, parsedUrl, resp)
	case http.StatusOK:
		return s.singleDownloadStream(ctx, parsedUrl, resp)
	default:
		return nil, fmt.Errorf("probe server unexpected status code: %d", resp.StatusCode)
	}
}

// Probe server to determine whether it supports range requests
func (s *DownloadService) probeServer(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create probe server request: %w", err)
	}
	req.Header.Set(constant.HeaderRange, "bytes=0-0")
	req.Header.Set(constant.HeaderAcceptEncoding, "identity")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("probe server: %w", err)
	}

	return resp, nil
}

func (s *DownloadService) segmentedDownloadStream(ctx context.Context, url *url.URL, probeResp *http.Response) ([]byte, error) {
	totalBytes, err := parseContentRange(probeResp.Header.Get(constant.HeaderContentRange))
	if err != nil {
		return nil, fmt.Errorf("parse content range: %w", err)
	}

	fileName := resolveFilename(probeResp, url)
	file, err := s.createFile(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	filePath := file.Name()
	if err := file.Truncate(totalBytes); err != nil {
		return nil, fmt.Errorf("truncate file: %w", err)
	}

	conns := DefaultConnections
	if totalBytes < conns {
		conns = totalBytes
	}

	if conns == 0 {
		conns = 1
	}

	var wg sync.WaitGroup
	errCh := make(chan error, conns)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	for i := range conns {
		start := i * totalBytes / conns
		end := (i+1)*totalBytes/conns - 1

		wg.Add(1)

		go func(start, end int64) {
			defer wg.Done()
			if err := s.downloadSegment(ctx, url.String(), file, start, end, totalBytes); err != nil {
				errCh <- err
				cancel()
			}
			slog.Info("downloaded", file.Name(), start, end)
		}(start, end)
	}

	wg.Wait()
	close(errCh)

	if err, ok := <-errCh; ok {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("download segment failed: %w", err)
	}

	if err := file.Sync(); err != nil {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("sync downloaded file: %w", err)
	}

	return nil, nil
}

func (s *DownloadService) downloadSegment(ctx context.Context, url string, file *os.File, start int64, end int64, totalBytes int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create download segment request: %w", err)
	}
	req.Header.Set(constant.HeaderRange, fmt.Sprintf("bytes=%d-%d", start, end))
	req.Header.Set(constant.HeaderAcceptEncoding, "identity")

	slog.Info("start downloading segment", "start", start, "end", end)
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("download segment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("download segment unexpected status code: %d", resp.StatusCode)
	}

	expectedRange := fmt.Sprintf("bytes %d-%d/%d", start, end, totalBytes)

	if strings.TrimSpace(resp.Header.Get(constant.HeaderContentRange)) != expectedRange {
		return fmt.Errorf(
			"unexpected Content-Range: got %q, expected %q",
			resp.Header.Get("Content-Range"),
			expectedRange,
		)
	}

	expectedSize := end - start + 1

	writer := io.NewOffsetWriter(file, start)
	limitedBody := io.LimitReader(resp.Body, expectedSize)

	written, err := io.Copy(writer, limitedBody)
	if err != nil {
		return fmt.Errorf("write download segment: %w", err)
	}

	if written != expectedSize {
		return fmt.Errorf("incomplete segment: received %d bytes, expected %d", written, expectedSize)
	}

	return nil
}

func (s *DownloadService) singleDownloadStream(ctx context.Context, url *url.URL, probeResp *http.Response) ([]byte, error) {
	fileName := resolveFilename(probeResp, url)
	file, err := s.createFile(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	_, err = io.Copy(file, probeResp.Body)
	if err != nil {
		os.Remove(file.Name())
		return nil, fmt.Errorf("copy response body: %w", err)
	}

	if err := file.Sync(); err != nil {
		os.Remove(file.Name())
		return nil, fmt.Errorf("sync downloaded file: %w", err)
	}

	return nil, nil
}

func (s *DownloadService) createFile(filename string) (*os.File, error) {
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	for i := 0; ; i++ {
		candidate := filename

		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", name, i, ext)
		}

		fullPath := filepath.Join(s.downloadDir, candidate)

		file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)

		if err == nil {
			return file, nil
		}

		if !os.IsExist(err) {
			return nil, fmt.Errorf("create file %s: %w", candidate, err)
		}
	}
}

func resolveFilename(resp *http.Response, parsedURL *url.URL) string {
	disposition := resp.Header.Get(constant.HeaderContentDisposition)
	if fileName := fileNameFromDisposition(disposition); fileName != "" {
		return sanitizeFilename(fileName)
	}

	if parsedURL != nil {
		if base := path.Base(parsedURL.Path); base != "." && base != "/" && base != "" {
			return sanitizeFilename(base)
		}
	}

	return DefaultDownloadFileName
}

func fileNameFromDisposition(disposition string) string {
	if disposition == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(disposition)
	if err != nil {
		return ""
	}

	if raw := params["filename*"]; raw != "" {
		return decodeRFC5987Filename(raw)
	}

	return params["filename"]
}

func decodeRFC5987Filename(raw string) string {
	parts := strings.SplitN(raw, "'", 3)
	if len(parts) == 3 {
		raw = parts[2]
	}

	decoded, err := url.PathUnescape(raw)
	if err != nil {
		return ""
	}

	return decoded
}

func sanitizeFilename(filename string) string {
	filename = strings.TrimSpace(filename)
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = path.Base(filename)

	filename = strings.Map(func(r rune) rune {
		switch {
		case r < 32:
			return -1
		case strings.ContainsRune(`<>:"/\|?*`, r):
			return '_'
		default:
			return r
		}
	}, filename)

	if filename == "" || filename == "." {
		return "download"
	}

	return filename
}

// parseContentRange extracts the total resource size from Content-Range
func parseContentRange(value string) (int64, error) {
	var start, end, total int64

	n, err := fmt.Sscanf(strings.TrimSpace(value), "bytes %d-%d/%d",
		&start, &end, &total)

	if err != nil || n != 3 {
		return 0, fmt.Errorf("malformed Content-Range: %q", value)
	}

	if start != 0 || end != 0 || total <= 0 {
		return 0, fmt.Errorf("invalid probe Content-Range: %q", value)
	}

	return total, nil
}

func parseUrl(rawUrl string) (*url.URL, error) {
	parsedUrl, err := url.Parse(rawUrl)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}

	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme: %s", parsedUrl.Scheme)
	}

	if parsedUrl.Host == "" {
		return nil, fmt.Errorf("invalid url: %s", rawUrl)
	}

	return parsedUrl, nil
}

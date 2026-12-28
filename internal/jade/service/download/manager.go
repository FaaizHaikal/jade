package download

import (
	"context"
	"errors"
	"fmt"
	"jade/internal/apperr"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/dto/message"
	"jade/internal/jade/repository"
	"jade/internal/jade/service/event/producer"
	"jade/internal/jade/service/setting"
	"log"
	"net/http"
	"os"
	"sort"
	"sync"
)

type runningDownload struct {
	cancel context.CancelFunc
	done   chan struct{}
	record *dao.Download
	reason cancelReason
}

type DownloadNotifier interface {
	NotifyCompleted(record *dao.Download)
	NotifyFailed(record *dao.Download)
}

type cancelReason uint8

const (
	cancelReasonPause cancelReason = iota
	cancelReasonCancel
)

type DownloadManager struct {
	mu      sync.RWMutex
	running map[string]*runningDownload

	client        *http.Client
	repo          repository.DownloadRepository
	producer      *producer.ActiveDownloadProducer
	single        TransferStrategy
	segmented     TransferStrategy
	fileManager   FileManager
	settingReader setting.Reader
	speedLimiter  *SpeedLimiter
	notifier      DownloadNotifier
}

func NewDownloadManager(
	client *http.Client,
	repo repository.DownloadRepository,
	activeProducer *producer.ActiveDownloadProducer,
	fileManager FileManager,
	single TransferStrategy,
	segmented TransferStrategy,
	settingReader setting.Reader,
) *DownloadManager {
	return &DownloadManager{
		running:       make(map[string]*runningDownload),
		client:        client,
		repo:          repo,
		producer:      activeProducer,
		fileManager:   fileManager,
		single:        single,
		segmented:     segmented,
		settingReader: settingReader,
		speedLimiter:  NewSpeedLimiter(settingReader),
	}
}

func (m *DownloadManager) Initialize(ctx context.Context) error {
	downloads, err := m.repo.GetDownloadsByStatus(
		ctx,
		constant.DownloadStatusDownloading,
		constant.DownloadStatusQueued,
	)
	if err != nil {
		return err
	}

	persistCtx := context.WithoutCancel(ctx)
	for _, record := range downloads {
		record.Status = constant.DownloadStatusPaused
		record.LastError = ""
		if err := m.repo.UpdateHistory(persistCtx, record); err != nil {
			return fmt.Errorf("pause download %s during initialization: %w", record.ID, err)
		}
	}
	return nil
}

func (m *DownloadManager) hasSlot() bool {
	limit := m.settingReader.GetSetting().Network.MaxConcurrentDownloads
	if limit <= 0 {
		return true
	}
	m.mu.RLock()
	running := len(m.running)
	m.mu.RUnlock()
	return running < limit
}

func (m *DownloadManager) SetDownloadNotifier(notifier DownloadNotifier) {
	m.notifier = notifier
}

func (m *DownloadManager) CanStart(ctx context.Context, id string) (bool, error) {
	record, err := m.repo.GetDownload(ctx, id)
	if err != nil {
		return false, err
	}
	if record == nil {
		return false, fmt.Errorf("download %s not found", id)
	}
	if record.Status != constant.DownloadStatusPaused &&
		record.Status != constant.DownloadStatusQueued {
		return false, fmt.Errorf("download %s cannot be started from status %s", id, record.Status)
	}
	return m.hasSlot(), nil
}

func (m *DownloadManager) Schedule(ctx context.Context) {
	limit := m.settingReader.GetSetting().Network.MaxConcurrentDownloads
	for limit <= 0 || m.hasSlot() {
		m.mu.RLock()
		runningCount := len(m.running)
		m.mu.RUnlock()
		if limit > 0 && runningCount >= limit {
			return
		}

		queued, err := m.repo.GetDownloadsByStatus(context.WithoutCancel(ctx), constant.DownloadStatusQueued)
		if err != nil {
			log.Printf("schedule queued downloads: %v", err)
			return
		}
		sort.Slice(queued, func(i, j int) bool {
			return queued[i].CreatedAt.Time.Before(queued[j].CreatedAt.Time)
		})
		if len(queued) == 0 {
			return
		}
		m.Start(context.WithoutCancel(ctx), queued[0])
	}
}

func (m *DownloadManager) Enqueue(ctx context.Context, record *dao.Download) {
	m.Schedule(ctx)
}

func (m *DownloadManager) Start(ctx context.Context, record *dao.Download) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	runtime := &runningDownload{
		cancel: cancel,
		done:   make(chan struct{}),
		record: record,
		reason: cancelReasonPause,
	}

	m.mu.Lock()
	m.running[record.ID] = runtime
	m.mu.Unlock()
	m.launch(ctx, runtime)
}

func (m *DownloadManager) Pause(ctx context.Context, id string) error {
	m.mu.RLock()
	runtime, exists := m.running[id]
	m.mu.RUnlock()
	if !exists {
		return fmt.Errorf("download %s is not running", id)
	}

	m.mu.Lock()
	runtime.reason = cancelReasonPause
	m.mu.Unlock()
	runtime.cancel()
	<-runtime.done
	return nil
}

func (m *DownloadManager) Resume(ctx context.Context, id string) error {
	m.mu.RLock()
	_, exists := m.running[id]
	m.mu.RUnlock()
	if exists {
		return fmt.Errorf("download %s is already running", id)
	}

	record, err := m.preflightResume(ctx, id)
	if err != nil {
		return err
	}
	if !m.hasSlot() {
		return apperr.New(apperr.CodeConcurrentLimit, "maximum concurrent download limit reached")
	}

	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	runtime := &runningDownload{
		cancel: cancel,
		done:   make(chan struct{}),
		record: record,
		reason: cancelReasonPause,
	}

	m.mu.Lock()
	if _, exists := m.running[id]; exists {
		m.mu.Unlock()
		cancel()
		return fmt.Errorf("download %s is already running", id)
	}
	m.running[id] = runtime
	m.mu.Unlock()
	m.launch(runCtx, runtime)
	return nil
}

func (m *DownloadManager) Cancel(ctx context.Context, id string) error {
	m.mu.RLock()
	runtime, exists := m.running[id]
	m.mu.RUnlock()

	if exists {
		m.mu.Lock()
		runtime.reason = cancelReasonCancel
		m.mu.Unlock()
		runtime.cancel()
		<-runtime.done
		return nil
	}

	record, err := m.repo.GetDownload(ctx, id)
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("download %s not found", id)
	}
	if record.Status != constant.DownloadStatusQueued &&
		record.Status != constant.DownloadStatusPaused {
		return fmt.Errorf("download %s cannot be cancelled from status %s", id, record.Status)
	}

	record.Status = constant.DownloadStatusCancelled
	record.LastError = ""
	m.cleanupRecord(record)
	persistCtx := context.WithoutCancel(ctx)
	if err := m.repo.UpdateHistory(persistCtx, record); err != nil {
		return fmt.Errorf("cancel download %s: %w", id, err)
	}
	m.producer.Delete(id)
	return nil
}

func (m *DownloadManager) Retry(ctx context.Context, id string) error {
	m.mu.RLock()
	_, exists := m.running[id]
	m.mu.RUnlock()
	if exists {
		return fmt.Errorf("download %s is already running", id)
	}

	record, err := m.repo.GetDownload(ctx, id)
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("download %s not found", id)
	}
	if record.Status != constant.DownloadStatusFailed &&
		record.Status != constant.DownloadStatusCancelled &&
		record.Status != constant.DownloadStatusCompleted {
		return fmt.Errorf("download %s cannot be retried from status %s", id, record.Status)
	}

	if record.TempPath != "" {
		m.cleanupRecord(record)
	}
	if err := m.repo.DeleteSegments(context.WithoutCancel(ctx), id); err != nil {
		return err
	}

	record.Status = constant.DownloadStatusQueued
	record.LastError = ""
	record.CompletedAt = dao.NullUnixMilliTime{}
	record.TotalBytes = 0
	record.DownloadedBytes = 0
	record.SupportsRanges = false
	record.ETag = ""

	persistCtx := context.WithoutCancel(ctx)
	if err := m.repo.UpdateHistory(persistCtx, record); err != nil {
		return fmt.Errorf("retry download %s: %w", id, err)
	}
	m.Schedule(persistCtx)
	return nil
}

func (m *DownloadManager) RemoveHistory(ctx context.Context, id string) error {
	m.mu.RLock()
	_, exists := m.running[id]
	m.mu.RUnlock()
	if exists {
		return fmt.Errorf("download %s is still running", id)
	}

	record, err := m.repo.GetDownload(ctx, id)
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("download %s not found", id)
	}
	persistCtx := context.WithoutCancel(ctx)
	if err := m.repo.DeleteHistory(persistCtx, id); err != nil {
		return err
	}
	m.producer.Delete(id)
	return nil
}

func (m *DownloadManager) DeleteFileAndHistory(ctx context.Context, id string) error {
	m.mu.RLock()
	_, exists := m.running[id]
	m.mu.RUnlock()
	if exists {
		return fmt.Errorf("download %s is still running", id)
	}

	record, err := m.repo.GetDownload(ctx, id)
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("download %s not found", id)
	}
	if err := removeDownloadedFile(m.fileManager, record); err != nil {
		return err
	}

	persistCtx := context.WithoutCancel(ctx)
	if err := m.repo.DeleteHistory(persistCtx, id); err != nil {
		return err
	}
	m.producer.Delete(id)
	return nil
}

func removeDownloadedFile(fileManager FileManager, record *dao.Download) error {
	fileName := record.FileName
	directory := record.DestinationPath
	if record.TempPath != "" {
		fileName = record.TempPath
		directory = ""
	}
	if err := fileManager.Remove(fileName, directory); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete downloaded file %s: %w", fileName, err)
	}
	return nil
}

func (m *DownloadManager) preflightResume(ctx context.Context, id string) (*dao.Download, error) {
	record, err := m.repo.GetDownload(ctx, id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, fmt.Errorf("download %s not found", id)
	}
	if record.Status != constant.DownloadStatusPaused &&
		record.Status != constant.DownloadStatusQueued {
		return nil, fmt.Errorf("download %s cannot be resumed from status %s", id, record.Status)
	}
	if record.Status == constant.DownloadStatusQueued {
		return record, nil
	}
	if record.TempPath == "" {
		return nil, apperr.New(apperr.CodeTempFileMissing, fmt.Sprintf("temporary file missing for download %s", id))
	}
	if _, err := os.Stat(record.TempPath); err != nil {
		if os.IsNotExist(err) {
			return nil, apperr.New(apperr.CodeTempFileMissing, fmt.Sprintf("temporary file missing for download %s", id))
		}
		return nil, fmt.Errorf("check temporary file for download %s: %w", id, err)
	}
	return record, nil
}

func (m *DownloadManager) launch(ctx context.Context, runtime *runningDownload) {
	go func() {
		defer close(runtime.done)
		defer runtime.cancel()
		defer func() {
			m.mu.Lock()
			delete(m.running, runtime.record.ID)
			m.mu.Unlock()
			m.Schedule(context.WithoutCancel(ctx))
		}()

		m.execute(ctx, runtime)
	}()
}

func (m *DownloadManager) execute(ctx context.Context, runtime *runningDownload) {
	record := runtime.record
	if record.Status != constant.DownloadStatusQueued &&
		record.Status != constant.DownloadStatusPaused {
		log.Printf("download %s cannot execute from status %s", record.ID, record.Status)
		return
	}

	initialStart := record.Status == constant.DownloadStatusQueued
	record.Status = constant.DownloadStatusDownloading
	persistCtx := context.WithoutCancel(ctx)
	if err := m.repo.UpdateHistory(persistCtx, record); err != nil {
		log.Printf("update download status: %v", err)
		return
	}

	m.producer.Register(message.ActiveDownload{
		ID:              record.ID,
		Status:          record.Status,
		TotalBytes:      record.TotalBytes,
		DownloadedBytes: record.DownloadedBytes,
		SpeedUnit:       m.settingReader.GetSetting().General.SpeedDisplayUnit,
	})

	err := m.run(ctx, record, initialStart)
	switch {
	case errors.Is(err, context.Canceled):
		m.mu.RLock()
		reason := runtime.reason
		m.mu.RUnlock()
		if reason == cancelReasonCancel {
			record.Status = constant.DownloadStatusCancelled
			record.LastError = ""
			m.cleanupRecord(record)
		} else {
			record.Status = constant.DownloadStatusPaused
			record.LastError = ""
		}
	case err != nil:
		record.Status = constant.DownloadStatusFailed
		record.LastError = err.Error()
		m.cleanupRecord(record)
	default:
		record.Status = constant.DownloadStatusCompleted
		record.CompletedAt = dao.NewNullUnixMilliTimeNow()
	}

	if m.notifier != nil {
		switch record.Status {
		case constant.DownloadStatusCompleted:
			m.notifier.NotifyCompleted(record)
		case constant.DownloadStatusFailed:
			m.notifier.NotifyFailed(record)
		}
	}

	m.producer.Register(message.ActiveDownload{
		ID:              record.ID,
		Status:          record.Status,
		DownloadedBytes: record.DownloadedBytes,
		TotalBytes:      record.TotalBytes,
		LastError:       record.LastError,
		SpeedUnit:       m.settingReader.GetSetting().General.SpeedDisplayUnit,
	})
	m.producer.Emit()
	m.producer.Delete(record.ID)

	if err := m.repo.UpdateHistory(persistCtx, record); err != nil {
		log.Printf("update download history: %v", err)
	}
}

func (m *DownloadManager) cleanupRecord(record *dao.Download) {
	if record.TempPath != "" {
		if err := m.fileManager.Remove(record.TempPath, record.DestinationPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("remove temporary file for download %s: %v", record.ID, err)
		}
		record.TempPath = ""
		record.DownloadedBytes = 0
	}
}

func addDownloadProgress(record *dao.Download, n int64) {
	record.DownloadedBytes += n
	if record.TotalBytes <= 0 {
		record.TotalBytes = record.DownloadedBytes
	} else if record.DownloadedBytes > record.TotalBytes {
		record.DownloadedBytes = record.TotalBytes
	}
}

func (m *DownloadManager) run(ctx context.Context, record *dao.Download, initialStart bool) error {
	parsedURL, err := ParseURL(record.URL)
	if err != nil {
		return err
	}

	resp, err := m.probe(ctx, parsedURL.String())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var totalBytes int64
	switch resp.StatusCode {
	case http.StatusPartialContent:
		totalBytes, err = ParseContentRange(resp.Header.Get(constant.HeaderContentRange))
		if err != nil {
			resp.Body.Close()
			return fmt.Errorf("parse content range: %w", err)
		}
	case http.StatusOK:
		totalBytes = resp.ContentLength
		if totalBytes < 0 {
			totalBytes = 0
		}
	}

	record.TotalBytes = totalBytes
	record.ContentType = resp.Header.Get(constant.HeaderContentType)
	record.ETag = resp.Header.Get(constant.HeaderEtag)
	record.SupportsRanges = resp.StatusCode == http.StatusPartialContent
	if record.FileName == "" {
		record.FileName, err = ResolveFileName(resp, parsedURL, constant.DefaultDownloadFileName, record.DestinationPath)
		if err != nil {
			resp.Body.Close()
			return err
		}
	} else if initialStart {
		record.FileName, err = ResolveAvailableFileName(record.FileName, record.DestinationPath)
		if err != nil {
			resp.Body.Close()
			return err
		}
	}

	m.producer.Register(message.ActiveDownload{
		ID:              record.ID,
		Status:          record.Status,
		DownloadedBytes: record.DownloadedBytes,
		TotalBytes:      record.TotalBytes,
		SpeedUnit:       m.settingReader.GetSetting().General.SpeedDisplayUnit,
	})
	if err := m.repo.UpdateHistory(ctx, record); err != nil {
		resp.Body.Close()
		return fmt.Errorf("failed to update history: %w", err)
	}

	req := TransferRequest{
		Record:        record,
		ProbeResponse: resp,
		OnProgress: func(n int64) {
			addDownloadProgress(record, n)
			m.producer.AddDownloadedBytes(record.ID, n)
		},
	}

	var strategy TransferStrategy
	switch resp.StatusCode {
	case http.StatusPartialContent:
		strategy = m.segmented
	case http.StatusOK:
		strategy = m.single
	default:
		resp.Body.Close()
		return fmt.Errorf("probe server unexpected status code: %d", resp.StatusCode)
	}

	return strategy.Execute(ctx, req)
}

func (m *DownloadManager) probe(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create probe server request: %w", err)
	}
	req.Header.Set(constant.HeaderRange, "bytes=0-0")
	req.Header.Set(constant.HeaderAcceptEncoding, "identity")

	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("probe server: %w", err)
	}
	return resp, nil
}

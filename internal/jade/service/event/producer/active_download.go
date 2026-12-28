package producer

import (
	"jade/internal/constant"
	"jade/internal/jade/dto/message"
	"jade/internal/jade/service/event"
	"math"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ActiveDownloadProducer struct {
	mu       sync.RWMutex
	emitter  event.Emitter
	payloads map[string]message.ActiveDownload
	samples  map[string]downloadProgress
}

var _ event.BackgroundProducer = (*ActiveDownloadProducer)(nil)

type (
	// download progress are previous record of active downloads
	downloadProgress struct {
		downloadedBytes int64
		sampledAt       time.Time
		speed           int64
	}
)

func NewActiveDownloadProducer(emitter event.Emitter) *ActiveDownloadProducer {
	return &ActiveDownloadProducer{
		emitter:  emitter,
		payloads: make(map[string]message.ActiveDownload),
		samples:  make(map[string]downloadProgress),
	}
}

func (p *ActiveDownloadProducer) ID() constant.ProducerID {
	return constant.ProducerActiveDownload
}

func (p *ActiveDownloadProducer) RegisterEvent() {
	application.RegisterEvent[map[string]message.ActiveDownload](string(constant.EventActiveDownload))
}

func (p *ActiveDownloadProducer) Emit() {
	p.mu.Lock()
	now := time.Now()
	snapshots := make(map[string]message.ActiveDownload, len(p.payloads))

	for id, payload := range p.payloads {
		prev := p.samples[id]

		speed := calculateSpeed(prev, payload.DownloadedBytes, now)
		payload.Speed = speed

		p.samples[id] = downloadProgress{
			downloadedBytes: payload.DownloadedBytes,
			sampledAt:       now,
			speed:           payload.Speed,
		}

		p.payloads[id] = payload
		snapshots[id] = payload
	}

	p.mu.Unlock()
	p.emitter.Emit(constant.EventActiveDownload, snapshots)
}

func (p *ActiveDownloadProducer) ShouldEmit() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return len(p.payloads) > 0
}

func (p *ActiveDownloadProducer) Interval() time.Duration {
	return 500 * time.Millisecond
}

// Register payload will overwrite existing
func (p *ActiveDownloadProducer) Register(payload message.ActiveDownload) {
	p.mu.Lock()
	defer p.mu.Unlock()

	_, exists := p.payloads[payload.ID]

	p.payloads[payload.ID] = payload

	if !exists {
		p.samples[payload.ID] = downloadProgress{
			downloadedBytes: payload.DownloadedBytes,
			sampledAt:       time.Now(),
		}
	}
}

// Delete payload by id
func (p *ActiveDownloadProducer) Delete(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.payloads, id)
	delete(p.samples, id)
}

// Add downloaded bytes progress
func (p *ActiveDownloadProducer) AddDownloadedBytes(id string, n int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	payload, exists := p.payloads[id]
	if !exists {
		return
	}

	payload.DownloadedBytes += n
	if payload.TotalBytes <= 0 {
		payload.TotalBytes = payload.DownloadedBytes
	} else if payload.DownloadedBytes > payload.TotalBytes {
		payload.DownloadedBytes = payload.TotalBytes
	}
	p.payloads[id] = payload
}

func calculateSpeed(previous downloadProgress, downloadedBytes int64, now time.Time) int64 {
	elapsed := now.Sub(previous.sampledAt).Seconds()

	if elapsed <= 0 {
		return previous.speed
	}

	delta := downloadedBytes - previous.downloadedBytes

	if delta <= 0 {
		return 0
	}

	instantSpeed := float64(delta) / elapsed

	// time-based exponential moving average.
	tau := 1.0 // seconds
	alpha := 1 - math.Exp(-elapsed/tau)

	smoothed := float64(previous.speed)*(1-alpha) +
		instantSpeed*alpha

	return int64(smoothed)
}

package producer

import (
	"jade/internal/constant"
	"jade/internal/jade/dto/message"
	"jade/internal/jade/service/event"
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

		elapsed := now.Sub(prev.sampledAt).Seconds()
		if elapsed > 0 {
			delta := payload.DownloadedBytes - prev.downloadedBytes
			instantSpeed := int64(float64(delta) / elapsed)
			if prev.speed > 0 {
				payload.Speed = int64(float64(prev.speed)*0.6 + float64(instantSpeed)*0.4)
			} else {
				payload.Speed = instantSpeed
			}
		}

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
	p.payloads[id] = payload
}

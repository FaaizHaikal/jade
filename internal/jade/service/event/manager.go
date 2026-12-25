package event

import (
	"context"
	"jade/internal/constant"
	"time"
)

type EventManager struct {
	producers   map[constant.ProducerID]Producer
	backgrounds []BackgroundProducer
}

func NewEventManager() *EventManager {
	return &EventManager{}
}

func (e *EventManager) Register(p Producer) {
	if e.producers == nil {
		e.producers = map[constant.ProducerID]Producer{}
	}

	e.producers[p.ID()] = p
	p.RegisterEvent()

	// register to background if p also type background producer
	if bp, ok := p.(BackgroundProducer); ok {
		e.backgrounds = append(e.backgrounds, bp)
	}
}

// Get returns only Producer type
func (e *EventManager) Get(id constant.ProducerID) Producer {
	return e.producers[id]
}

func (e *EventManager) RunBackgrounds(ctx context.Context) {
	for _, bp := range e.backgrounds {
		go run(ctx, bp)
	}
}

func run(ctx context.Context, bp BackgroundProducer) {
	ticker := time.NewTicker(bp.Interval())
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if bp.ShouldEmit() {
				bp.Emit()
			}
		}
	}
}

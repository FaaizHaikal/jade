package event

import (
	"jade/internal/constant"
	"time"
)

// Producer is callable wails event emitter
type Producer interface {
	ID() constant.ProducerID
	RegisterEvent()
	Emit()
}

// BackgroundProducer is background periodical Producer
type BackgroundProducer interface {
	Producer
	ShouldEmit() bool
	Interval() time.Duration
}

package event

import (
	"jade/internal/constant"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Emitter interface {
	Emit(eventName constant.EventName, payload any)
}

type WailsEmitter struct {
	app *application.App
}

func NewEmitter(app *application.App) *WailsEmitter {
	return &WailsEmitter{
		app: app,
	}
}

func (e *WailsEmitter) Emit(eventName constant.EventName, payload any) {
	e.app.Event.Emit(string(eventName), payload)
}

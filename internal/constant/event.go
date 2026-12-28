package constant

type ProducerID string

const (
	ProducerActiveDownload ProducerID = "active-download"
)

type EventName string

const (
	EventActiveDownload  EventName = "download:active"
	EventSettingsUpdated EventName = "settings:updated"
)

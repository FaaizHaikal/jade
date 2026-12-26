package constant

type DownloadStatus string

const (
	DownloadStatusQueued      DownloadStatus = "queued"
	DownloadStatusDownloading DownloadStatus = "downloading"
	DownloadStatusPaused      DownloadStatus = "paused"
	DownloadStatusCompleted   DownloadStatus = "completed"
	DownloadStatusFailed      DownloadStatus = "failed"
	DownloadStatusCancelled   DownloadStatus = "cancelled"
)

func (d DownloadStatus) Valid() bool {
	switch d {
	case DownloadStatusQueued, DownloadStatusDownloading, DownloadStatusPaused,
		DownloadStatusCompleted, DownloadStatusFailed, DownloadStatusCancelled:
		return true
	}
	return false
}

type DownloadCategory string

const (
	DownloadCategoryGeneral  DownloadCategory = "general"
	DownloadCategoryDocument DownloadCategory = "document"
	DownloadCategoryAudio    DownloadCategory = "audio"
	DownloadCategoryImage    DownloadCategory = "image"
	DownloadCategoryVideo    DownloadCategory = "video"
	DownloadCategoryArchive  DownloadCategory = "archive"
	DownloadCategoryProgram  DownloadCategory = "program"
)

func (d DownloadCategory) Valid() bool {
	switch d {
	case DownloadCategoryGeneral, DownloadCategoryDocument, DownloadCategoryAudio,
		DownloadCategoryImage, DownloadCategoryVideo, DownloadCategoryArchive,
		DownloadCategoryProgram:
		return true
	}
	return false
}

type SpeedUnit string

const (
	SpeedUnitMegabytesPerSecond SpeedUnit = "MB/s"
	SpeedUnitMegabitsPerSecond  SpeedUnit = "Mbps"
)

func (u SpeedUnit) Valid() bool {
	switch u {
	case SpeedUnitMegabytesPerSecond, SpeedUnitMegabitsPerSecond:
		return true
	default:
		return false
	}
}

const (
	DefaultDownloadFileName = "download"
)

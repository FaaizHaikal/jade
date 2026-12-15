package constant

type DownloadStatus uint8

const (
	DownloadStatusQueued      DownloadStatus = 0
	DownloadStatusDownloading DownloadStatus = 10
	DownloadStatusPaused      DownloadStatus = 20
	DownloadStatusCompleted   DownloadStatus = 30
	DownloadStatusFailed      DownloadStatus = 40
	DownloadStatusCancelled   DownloadStatus = 50
)

func (d DownloadStatus) Valid() bool {
	switch d {
	case DownloadStatusQueued, DownloadStatusDownloading, DownloadStatusPaused,
		DownloadStatusCompleted, DownloadStatusFailed, DownloadStatusCancelled:
		return true
	}
	return false
}

type SegmentStatus uint8

const (
	SegmentStatusPending     SegmentStatus = 0
	SegmentStatusDownloading SegmentStatus = 10
	SegmentStatusCompleted   SegmentStatus = 20
	SegmentStatusFailed      SegmentStatus = 30
)

func (s SegmentStatus) Valid() bool {
	switch s {
	case SegmentStatusPending, SegmentStatusDownloading,
		SegmentStatusCompleted, SegmentStatusFailed:
		return true
	}
	return false
}

type DownloadCategory uint8

const (
	DownloadCategoryGeneral  DownloadCategory = 0
	DownloadCategoryDocument DownloadCategory = 1
	DownloadCategoryMedia    DownloadCategory = 2
	DownloadCategoryArchive  DownloadCategory = 3
	DownloadCategoryProgram  DownloadCategory = 4
)

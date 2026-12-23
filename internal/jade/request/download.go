package request

import "jade/internal/constant"

type AddDownload struct {
	URL             string                    `json:"url"`
	FileName        string                    `json:"fileName"`
	Category        constant.DownloadCategory `json:"category"`
	DestinationPath string                    `json:"destinationPath"`
}

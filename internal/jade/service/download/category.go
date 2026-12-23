package download

import (
	"jade/internal/constant"
	"path/filepath"
	"strings"
)

func DetectCategory(filename string) constant.DownloadCategory {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".pdf", ".doc", ".docx", ".odt", ".rtf", ".txt", ".md", ".tex",
		".xls", ".xlsx", ".ods", ".csv",
		".ppt", ".pptx", ".odp",
		".epub", ".mobi":
		return constant.DownloadCategoryDocument

	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".oga", ".m4a",
		".wma", ".opus", ".aiff", ".aif", ".alac":
		return constant.DownloadCategoryAudio

	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp",
		".tif", ".tiff", ".ico", ".heic", ".heif", ".avif":
		return constant.DownloadCategoryImage

	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm",
		".m4v", ".mpg", ".mpeg", ".3gp", ".ts":
		return constant.DownloadCategoryVideo

	case ".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz", ".zst",
		".tgz", ".tbz2", ".iso":
		return constant.DownloadCategoryArchive

	case ".exe", ".msi", ".dmg", ".pkg", ".deb", ".rpm", ".apk",
		".appimage", ".flatpak", ".snap", ".bat", ".sh", ".ps1",
		".bin", ".run":
		return constant.DownloadCategoryProgram

	default:
		return constant.DownloadCategoryGeneral
	}
}

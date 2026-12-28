package download

import (
	"fmt"
	"jade/internal/apperr"
	"jade/internal/constant"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type FileManager interface {
	Create(fileName, directory string) (*os.File, error)
	Open(fileName, directory string) (*os.File, error)
	Sync(file *os.File) error
	Remove(fileName, directory string) error
}

var _ FileManager = (*LocalFileManager)(nil)

type LocalFileManager struct{}

func (f *LocalFileManager) Create(fileName, directory string) (*os.File, error) {
	dir, err := ResolvePath(directory)
	if err != nil {
		return nil, fmt.Errorf("resolve download path: %w", err)
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}

	fullPath := filepath.Join(dir, fileName)
	file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err == nil {
		return file, nil
	}
	if os.IsExist(err) {
		return nil, apperr.New(
			apperr.CodeFileAlreadyExists,
			fmt.Sprintf("file already exists: %s", fileName),
		)
	}
	return nil, fmt.Errorf("create file %s: %w", fileName, err)
}

func (f *LocalFileManager) Open(fileName, directory string) (*os.File, error) {
	directory, err := ResolvePath(directory)
	if err != nil {
		return nil, err
	}

	fullPath := filepath.Join(directory, fileName)
	file, err := os.OpenFile(fullPath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (f *LocalFileManager) Sync(file *os.File) error {
	return file.Sync()
}

func (f *LocalFileManager) Remove(fileName, directory string) error {
	if filepath.IsAbs(fileName) {
		return os.Remove(fileName)
	}
	directory, err := ResolvePath(directory)
	if err != nil {
		return err
	}

	fullPath := filepath.Join(directory, fileName)
	return os.Remove(fullPath)
}

func ResolveFileName(resp *http.Response, parsedURL *url.URL, defaultName, directory string) (string, error) {
	if resp != nil {
		disposition := resp.Header.Get(constant.HeaderContentDisposition)
		if fileName := fileNameFromDisposition(disposition); fileName != "" {
			return ResolveAvailableFileName(sanitizeFilename(fileName), directory)
		}

		if resp.Request != nil && resp.Request.URL != nil {
			parsedURL = resp.Request.URL
		}
	}

	if parsedURL != nil {
		if fileName := fileNameFromURL(parsedURL); fileName != "" {
			return ResolveAvailableFileName(fileName, directory)
		}
	}

	return ResolveAvailableFileName(defaultName, directory)
}

func fileNameFromURL(parsedURL *url.URL) string {
	if parsedURL == nil {
		return ""
	}

	base := path.Base(parsedURL.Path)
	if base == "." || base == "/" || base == "" {
		return ""
	}

	fileName := sanitizeFilename(base)
	if fileName == "" || fileName == "download" {
		return ""
	}

	ext := filepath.Ext(fileName)
	if ext == "" {
		if len(fileName) >= 64 {
			return ""
		}
		return fileName
	}

	extension := strings.TrimPrefix(ext, ".")
	if len(extension) > 10 {
		return ""
	}
	for _, r := range extension {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return ""
		}
	}

	return fileName
}

func ResolveAvailableFileName(fileName, directory string) (string, error) {
	dir, err := ResolvePath(directory)
	if err != nil {
		return "", fmt.Errorf("resolve download path: %w", err)
	}

	ext := filepath.Ext(fileName)
	name := strings.TrimSuffix(fileName, ext)

	for i := 0; ; i++ {
		candidate := fileName
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", name, i, ext)
		}

		_, err := os.Lstat(filepath.Join(dir, candidate))
		if os.IsNotExist(err) {
			return candidate, nil
		}
		if err != nil {
			return "", fmt.Errorf("resolve file name %s: %w", candidate, err)
		}
	}
}

func ResolvePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
	}

	return path, nil
}

func fileNameFromDisposition(disposition string) string {
	if disposition == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(disposition)
	if err != nil {
		return ""
	}

	if raw := params["filename*"]; raw != "" {
		return decodeRFC5987Filename(raw)
	}

	return params["filename"]
}

func decodeRFC5987Filename(raw string) string {
	parts := strings.SplitN(raw, "'", 3)
	if len(parts) == 3 {
		raw = parts[2]
	}

	decoded, err := url.PathUnescape(raw)
	if err != nil {
		return ""
	}

	return decoded
}

func sanitizeFilename(filename string) string {
	filename = strings.TrimSpace(filename)
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = path.Base(filename)

	filename = strings.Map(func(r rune) rune {
		switch {
		case r < 32:
			return -1
		case strings.ContainsRune(`<>:"/\|?*`, r):
			return '_'
		default:
			return r
		}
	}, filename)

	if filename == "" || filename == "." {
		return "download"
	}

	return filename
}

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

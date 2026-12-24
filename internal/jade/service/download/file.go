package download

import (
	"fmt"
	"jade/internal/constant"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func CreateFile(fileName, directory string) (*os.File, error) {
	dir, err := resolveDownloadPath(directory)
	if err != nil {
		return nil, fmt.Errorf("resolve download path: %w", err)
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}

	ext := filepath.Ext(fileName)
	name := strings.TrimSuffix(fileName, ext)

	for i := 0; ; i++ {
		candidate := fileName
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", name, i, ext)
		}

		fullPath := filepath.Join(dir, candidate)
		file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err == nil {
			return file, nil
		}

		if !os.IsExist(err) {
			return nil, fmt.Errorf("create file %s: %w", candidate, err)
		}
	}
}

func ResolveFileName(resp *http.Response, parsedURL *url.URL, defaultName string) string {
	if resp != nil {
		disposition := resp.Header.Get(constant.HeaderContentDisposition)
		if fileName := fileNameFromDisposition(disposition); fileName != "" {
			return sanitizeFilename(fileName)
		}
	}

	if parsedURL != nil {
		if base := path.Base(parsedURL.Path); base != "." && base != "/" && base != "" {
			return sanitizeFilename(base)
		}
	}

	return defaultName
}

func resolveDownloadPath(path string) (string, error) {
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

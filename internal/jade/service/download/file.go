package download

import (
	"jade/internal/constant"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
)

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

package download

import (
	"fmt"
	"net/url"
)

func ParseURL(rawUrl string) (*url.URL, error) {
	parsedUrl, err := url.Parse(rawUrl)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}

	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme: %s", parsedUrl.Scheme)
	}

	if parsedUrl.Host == "" {
		return nil, fmt.Errorf("invalid url: %s", rawUrl)
	}

	return parsedUrl, nil
}

package download

import (
	"errors"
	"jade/internal/apperr"
	"jade/internal/jade/dao"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveFileNamePrefersContentDisposition(t *testing.T) {
	resp := &http.Response{
		Header: http.Header{"Content-Disposition": []string{`attachment; filename="archive.zip"`}},
		Request: &http.Request{
			URL: &url.URL{Path: "/opaque-download-token"},
		},
	}

	resolved, err := ResolveFileName(resp, &url.URL{Path: "/opaque-download-token"}, "download", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if resolved != "archive.zip" {
		t.Fatalf("resolved name = %q, want %q", resolved, "archive.zip")
	}
}

func TestResolveFileNameRejectsOpaqueURLToken(t *testing.T) {
	opaqueToken := "Y8__5FYN4-GzdBz0Ki7gTOibg7vcDmBFe84YlvFZCPBVNZIsAIWyDqGsbTI_7qm7sVwBoWNC6f5fu61nEPkaVwZY"
	parsedURL, err := url.Parse("https://edge.example/f/" + opaqueToken)
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := ResolveFileName(&http.Response{Header: http.Header{}}, parsedURL, "download", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if resolved != "download" {
		t.Fatalf("resolved name = %q, want %q", resolved, "download")
	}
}

func TestResolveAvailableFileNameUsesNumberedCandidates(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"archive.zip", "archive (1).zip"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	resolved, err := ResolveAvailableFileName("archive.zip", dir)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != "archive (2).zip" {
		t.Fatalf("resolved name = %q, want %q", resolved, "archive (2).zip")
	}
}

func TestCreateReturnsDuplicateErrorWithoutRenaming(t *testing.T) {
	dir := t.TempDir()
	fileName := "archive.zip"
	if err := os.WriteFile(filepath.Join(dir, fileName), nil, 0644); err != nil {
		t.Fatal(err)
	}

	manager := &LocalFileManager{}
	_, err := manager.Create(fileName, dir)
	if err == nil {
		t.Fatal("Create returned nil error for existing file")
	}

	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("Create error = %T, want *apperr.Error", err)
	}
	if appErr.Code != apperr.CodeFileAlreadyExists {
		t.Fatalf("error code = %q, want %q", appErr.Code, apperr.CodeFileAlreadyExists)
	}
	if _, err := os.Stat(filepath.Join(dir, "archive (1).zip")); !os.IsNotExist(err) {
		t.Fatal("Create unexpectedly created a numbered candidate")
	}
}

func TestRemoveDownloadedFileIgnoresMissingFile(t *testing.T) {
	fileManager := &LocalFileManager{}
	record := &dao.Download{
		FileName:        "missing.zip",
		DestinationPath: t.TempDir(),
	}
	missing := filepath.Join(t.TempDir(), "missing.zip")
	record.TempPath = missing

	if err := removeDownloadedFile(fileManager, record); err != nil {
		t.Fatalf("removeDownloadedFile returned error for missing file: %v", err)
	}
}

func TestAddDownloadProgressDoesNotExceedKnownTotal(t *testing.T) {
	record := &dao.Download{TotalBytes: 10}

	addDownloadProgress(record, 12)

	if record.DownloadedBytes != 10 {
		t.Fatalf("downloaded bytes = %d, want 10", record.DownloadedBytes)
	}
}

func TestAddDownloadProgressUsesKnownSizeForUnknownTotal(t *testing.T) {
	record := &dao.Download{}

	addDownloadProgress(record, 25)

	if record.TotalBytes != 25 || record.DownloadedBytes != 25 {
		t.Fatalf("progress = %d/%d, want 25/25", record.DownloadedBytes, record.TotalBytes)
	}
}

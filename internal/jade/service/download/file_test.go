package download

import (
	"errors"
	"jade/internal/apperr"
	"os"
	"path/filepath"
	"testing"
)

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

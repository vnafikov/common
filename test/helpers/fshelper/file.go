package fshelper

import (
	"errors"
	"os"
	"testing"
)

const (
	dir          = "."
	tempFilename = "tempfile"
)

func CreateTempFile(t *testing.T, content string) *os.File {
	t.Helper()

	tempFile, err := os.CreateTemp(dir, tempFilename)
	if err != nil {
		t.Fatalf("cannot create temp file: %s", err)
	}

	defer func() {
		if err := tempFile.Close(); err != nil {
			t.Fatalf("cannot close temp file: %s", err)
		}
	}()

	if _, err := tempFile.WriteString(content); err != nil {
		t.Fatalf("cannot write string to temp file: %s", err)
	}
	return tempFile
}

func DeleteFile(t *testing.T, file *os.File) {
	t.Helper()

	path := file.Name()
	if err := os.Remove(path); err != nil {
		t.Fatalf("cannot delete file %q: %s", path, err)
	}
}

func DeleteFileIfExists(t *testing.T, file *os.File) {
	t.Helper()

	path := file.Name()
	err := os.Remove(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cannot delete file %q: %s", path, err)
	}
}

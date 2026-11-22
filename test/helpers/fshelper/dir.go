package fshelper

import (
	"os"
	"testing"
)

const tempDir = "tempdir"

func CreateTempDir(t *testing.T) (name string) {
	t.Helper()

	name, err := os.MkdirTemp(dir, tempDir)
	if err != nil {
		t.Fatalf("cannot create temp dir: %s", err)
	}

	return name
}

func DeleteDir(t *testing.T, path string) {
	t.Helper()

	if err := os.Remove(path); err != nil {
		t.Fatalf("cannot delete dir %q: %s", path, err)
	}
}

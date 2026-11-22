package compress_test

import (
	"compress/gzip"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/vnafikov/common/filesystem/compress"
	"github.com/vnafikov/common/test/helpers/fshelper"
)

const extensionGZIP = ".gz"

func TestGZIP(t *testing.T) {
	t.Parallel()

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		t.Fatalf("cannot open root directory %q: %s", rootPath, err)
	}

	t.Cleanup(func() { _ = root.Close() })

	tests := map[string]struct {
		inputRelPath              func(*os.File) string
		inputLevel                int
		inputShouldDeleteSource   bool
		isErrorExpected           bool
		compressedShouldBeDeleted bool
		sourceShouldBeDeleted     bool
	}{
		"GZIP": {
			inputRelPath:              nil,
			inputLevel:                gzip.BestSpeed,
			inputShouldDeleteSource:   false,
			isErrorExpected:           false,
			compressedShouldBeDeleted: false,
			sourceShouldBeDeleted:     false,
		},
		"GZIP and delete source": {
			inputRelPath:              nil,
			inputLevel:                gzip.BestSpeed,
			inputShouldDeleteSource:   true,
			isErrorExpected:           false,
			compressedShouldBeDeleted: false,
			sourceShouldBeDeleted:     true,
		},
		"Invalid compression level": {
			inputRelPath:              nil,
			inputLevel:                gzip.BestCompression + 1,
			inputShouldDeleteSource:   true,
			isErrorExpected:           true,
			compressedShouldBeDeleted: true,
			sourceShouldBeDeleted:     false,
		},
		"Source does not exist": {
			inputRelPath:              func(_ *os.File) string { return "not_exists" },
			inputLevel:                gzip.BestSpeed,
			inputShouldDeleteSource:   false,
			isErrorExpected:           true,
			compressedShouldBeDeleted: true,
			sourceShouldBeDeleted:     false,
		},
		"Compressed file already exists": {
			inputRelPath: func(tempFile *os.File) string {
				gzipRelPath := tempFile.Name() + extensionGZIP
				gzipFile, err := root.OpenFile(gzipRelPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
				if err != nil {
					t.Fatalf("cannot open file %q: %s", gzipRelPath, err)
				}

				if err := gzipFile.Close(); err != nil {
					t.Fatalf("cannot close file %q: %s", gzipRelPath, err)
				}

				return tempFile.Name()
			},
			inputLevel:                gzip.BestSpeed,
			inputShouldDeleteSource:   false,
			isErrorExpected:           true,
			compressedShouldBeDeleted: false,
			sourceShouldBeDeleted:     false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			tempFile := fshelper.CreateTempFile(t, content)
			t.Cleanup(func() { fshelper.DeleteFileIfExists(t, tempFile) })

			relPath := tempFile.Name()
			if test.inputRelPath != nil {
				relPath = test.inputRelPath(tempFile)
			}
			gzipRelPath := relPath + extensionGZIP
			t.Cleanup(func() {
				err := os.Remove(gzipRelPath)
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("cannot delete file %q: %s", gzipRelPath, err)
				}
			})

			if err := compress.GZIP(root, relPath, test.inputLevel, test.inputShouldDeleteSource); err != nil {
				if test.isErrorExpected {
					assertFileExists(t, root, gzipRelPath, !test.compressedShouldBeDeleted)
					return
				}

				t.Fatalf("GZIP() error = %q", err)
			}

			if test.isErrorExpected {
				t.Fatal("GZIP() expected error, got nil")
			}

			assertFileExists(t, root, relPath, !test.sourceShouldBeDeleted)
			result := readGZIPFile(t, root, gzipRelPath)
			if result != content {
				t.Errorf("GZIP file content = %q; want %q", result, content)
			}

			info, err := root.Stat(gzipRelPath)
			if err != nil {
				t.Fatalf("cannot get stat of file %q: %s", gzipRelPath, err)
			}

			mode := info.Mode().Perm()
			if mode != 0o600 {
				t.Errorf("GZIP file mode = %o; want 600", mode)
			}
		})
	}
}

func readGZIPFile(t *testing.T, root *os.Root, relPath string) string {
	t.Helper()

	f, err := root.Open(relPath)
	if err != nil {
		t.Fatalf("cannot open file %q: %s", relPath, err)
	}

	defer func() { _ = f.Close() }()

	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("cannot create reader for %q: %s", relPath, err)
	}

	defer func() {
		if err := r.Close(); err != nil {
			t.Errorf("cannot close reader: %s", err)
		}
	}()

	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("cannot read all from %q: %s", relPath, err)
	}

	return string(b)
}

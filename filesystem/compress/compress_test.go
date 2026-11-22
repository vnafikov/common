package compress_test

import (
	"errors"
	"io"
	"os"
	"testing"

	"github.com/vnafikov/common/filesystem/compress"
	"github.com/vnafikov/common/test/helpers/fshelper"
)

const (
	rootPath            = "."
	content             = "content"
	extensionCompressed = ".compressed"
)

var (
	errWriter      = errors.New("writer error")
	errWriterClose = errors.New("writer close error")
)

type nopWriteCloser struct {
	io.Writer
}

func (nopWriteCloser) Close() error {
	return nil
}

type writeCloserWithWriteError struct{}

func (writeCloserWithWriteError) Write(_ []byte) (int, error) {
	return 0, errWriter
}

func (writeCloserWithWriteError) Close() error {
	return nil
}

type writeCloserWithCloseError struct {
	io.Writer
}

func (writeCloserWithCloseError) Close() error {
	return errWriterClose
}

func TestCompress(t *testing.T) {
	t.Parallel()

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		t.Fatalf("cannot open root directory %q: %s", rootPath, err)
	}

	t.Cleanup(func() { _ = root.Close() })

	tests := map[string]struct {
		inputWriter               func(*os.File) (io.WriteCloser, error)
		inputCompressedRelPath    func(*testing.T, string) string
		inputRelPath              func(*os.File) string
		inputShouldDeleteSource   bool
		expectedError             error
		compressedShouldBeDeleted bool
		sourceShouldBeDeleted     bool
	}{
		"Compress": {
			inputWriter:               func(f *os.File) (io.WriteCloser, error) { return nopWriteCloser{Writer: f}, nil },
			inputCompressedRelPath:    nil,
			inputRelPath:              nil,
			inputShouldDeleteSource:   false,
			expectedError:             nil,
			compressedShouldBeDeleted: false,
			sourceShouldBeDeleted:     false,
		},
		"Compress and delete source": {
			inputWriter:               func(f *os.File) (io.WriteCloser, error) { return nopWriteCloser{Writer: f}, nil },
			inputCompressedRelPath:    nil,
			inputRelPath:              nil,
			inputShouldDeleteSource:   true,
			expectedError:             nil,
			compressedShouldBeDeleted: false,
			sourceShouldBeDeleted:     true,
		},
		"Writer returns error": {
			inputWriter:               func(_ *os.File) (io.WriteCloser, error) { return nil, errWriter },
			inputCompressedRelPath:    nil,
			inputRelPath:              nil,
			inputShouldDeleteSource:   true,
			expectedError:             errWriter,
			compressedShouldBeDeleted: true,
			sourceShouldBeDeleted:     false,
		},
		"Source does not exist": {
			inputWriter:               func(f *os.File) (io.WriteCloser, error) { return nopWriteCloser{Writer: f}, nil },
			inputCompressedRelPath:    nil,
			inputRelPath:              func(_ *os.File) string { return "not_exists" },
			inputShouldDeleteSource:   false,
			expectedError:             os.ErrNotExist,
			compressedShouldBeDeleted: true,
			sourceShouldBeDeleted:     false,
		},
		"Compressed file already exists": {
			inputWriter: func(f *os.File) (io.WriteCloser, error) { return nopWriteCloser{Writer: f}, nil },
			inputCompressedRelPath: func(t *testing.T, _ string) string {
				t.Helper()

				compressedTempFile := fshelper.CreateTempFile(t, content)
				t.Cleanup(func() { fshelper.DeleteFileIfExists(t, compressedTempFile) })

				return compressedTempFile.Name()
			},
			inputRelPath:              nil,
			inputShouldDeleteSource:   false,
			expectedError:             os.ErrExist,
			compressedShouldBeDeleted: false,
			sourceShouldBeDeleted:     false,
		},
		"Copy returns error": {
			inputWriter:               func(_ *os.File) (io.WriteCloser, error) { return writeCloserWithWriteError{}, nil },
			inputCompressedRelPath:    nil,
			inputRelPath:              nil,
			inputShouldDeleteSource:   false,
			expectedError:             errWriter,
			compressedShouldBeDeleted: true,
			sourceShouldBeDeleted:     false,
		},
		"Writer close returns error": {
			inputWriter:               func(f *os.File) (io.WriteCloser, error) { return writeCloserWithCloseError{Writer: f}, nil },
			inputCompressedRelPath:    nil,
			inputRelPath:              nil,
			inputShouldDeleteSource:   false,
			expectedError:             errWriterClose,
			compressedShouldBeDeleted: true,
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
			compressedRelPath := relPath + extensionCompressed
			if test.inputCompressedRelPath != nil {
				compressedRelPath = test.inputCompressedRelPath(t, relPath)
			}
			t.Cleanup(func() {
				err := os.Remove(compressedRelPath)
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("cannot delete file %q: %s", compressedRelPath, err)
				}
			})

			err := compress.Compress(root, test.inputWriter, compressedRelPath, relPath, test.inputShouldDeleteSource)
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("Compress() error = %q; want %q", err, test.expectedError)
			}

			if test.expectedError != nil {
				assertFileExists(t, root, compressedRelPath, !test.compressedShouldBeDeleted)
				return
			}

			assertFileExists(t, root, relPath, !test.sourceShouldBeDeleted)
			b, err := root.ReadFile(compressedRelPath)
			if err != nil {
				t.Fatalf("cannot read file %q: %s", compressedRelPath, err)
			}

			result := string(b)
			if result != content {
				t.Errorf("compressed file content = %q; want %q", result, content)
			}

			info, err := root.Stat(compressedRelPath)
			if err != nil {
				t.Fatalf("cannot get stat of file %q: %s", compressedRelPath, err)
			}

			mode := info.Mode().Perm()
			if mode != 0o600 {
				t.Errorf("compressed file mode = %o; want 600", mode)
			}
		})
	}
}

func assertFileExists(t *testing.T, root *os.Root, relPath string, expected bool) {
	t.Helper()

	_, err := root.Stat(relPath)
	if err != nil && expected {
		t.Errorf("cannot get stat of file %q: %s; want file to exist", relPath, err)
	}
	if !errors.Is(err, os.ErrNotExist) && !expected {
		t.Errorf("cannot get stat of file %q: %s; want os.ErrNotExist", relPath, err)
	}
}

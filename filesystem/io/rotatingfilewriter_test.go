package io_test

import (
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	filesystemio "github.com/vnafikov/common/filesystem/io"
	"github.com/vnafikov/common/test/helpers/fshelper"
)

const (
	rootPath = "."

	content    = "content"
	contentLen = int64(len(content))

	extensionGZIP = ".gz"
)

func TestRotatingFileWriter_Write(t *testing.T) {
	t.Parallel()

	root := openRoot(t)
	tests := map[string]struct {
		inputMaxSize              int64
		inputMaxFiles             int
		inputGZIPCompressionLevel int
		inputB                    []byte
		extension                 string
		expectedActiveContent     string
		expectedRotatedCount      int
	}{
		"Write without rotation": {
			inputMaxSize:              contentLen + 1,
			inputMaxFiles:             0,
			inputGZIPCompressionLevel: filesystemio.DisabledCompressionLevel,
			inputB:                    []byte("!"),
			extension:                 "",
			expectedActiveContent:     content + "!",
			expectedRotatedCount:      0,
		},
		"Write can exceed max size without rotation": {
			inputMaxSize:              contentLen + 1,
			inputMaxFiles:             0,
			inputGZIPCompressionLevel: filesystemio.DisabledCompressionLevel,
			inputB:                    []byte(" long write"),
			extension:                 "",
			expectedActiveContent:     content + " long write",
			expectedRotatedCount:      0,
		},
		"Write rotates when current size reached max size": {
			inputMaxSize:              contentLen,
			inputMaxFiles:             0,
			inputGZIPCompressionLevel: filesystemio.DisabledCompressionLevel,
			inputB:                    []byte("new"),
			extension:                 ".log",
			expectedActiveContent:     "new",
			expectedRotatedCount:      1,
		},
		"Write deletes rotated file when max files is one": {
			inputMaxSize:              contentLen,
			inputMaxFiles:             1,
			inputGZIPCompressionLevel: filesystemio.DisabledCompressionLevel,
			inputB:                    []byte("new"),
			extension:                 "",
			expectedActiveContent:     "new",
			expectedRotatedCount:      0,
		},
		"Write compresses rotated file": {
			inputMaxSize:              contentLen,
			inputMaxFiles:             2,
			inputGZIPCompressionLevel: gzip.BestSpeed,
			inputB:                    []byte("new"),
			extension:                 "",
			expectedActiveContent:     "new",
			expectedRotatedCount:      1,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			tempFile := createRotatingFile(t, root)
			newName := tempFile.Name() + test.extension
			if test.extension != "" {
				if err := root.Rename(tempFile.Name(), newName); err != nil {
					t.Fatalf("cannot rename file %q to %q: %s", tempFile.Name(), newName, err)
				}
			}

			w, err := filesystemio.NewRotatingFileWriter(
				rootPath,
				newName,
				test.inputMaxSize,
				test.inputMaxFiles,
				test.inputGZIPCompressionLevel,
			)
			if err != nil {
				t.Fatalf("NewRotatingFileWriter() error = %q", err)
			}

			n, err := w.Write(test.inputB)
			if err != nil {
				t.Fatalf("Write(%q) error = %q", string(test.inputB), err)
			}

			l := len(test.inputB)
			if n != l {
				t.Errorf("Write(%q) n = %d; want %d", string(test.inputB), n, l)
			}

			if err := w.Close(); err != nil {
				t.Fatalf("Close() error = %q", err)
			}

			activeContent := readRootFile(t, root, newName)
			if activeContent != test.expectedActiveContent {
				t.Errorf("active file content = %q; want %q", activeContent, test.expectedActiveContent)
			}

			var paths []string
			waitFor(t, func() bool {
				paths = rotatedFiles(t, root, newName)
				if len(paths) != test.expectedRotatedCount {
					return false
				}

				if test.inputGZIPCompressionLevel > filesystemio.DisabledCompressionLevel {
					for _, path := range paths {
						if !strings.HasSuffix(path, extensionGZIP) {
							return false
						}
					}
				}
				return true
			})
			if len(paths) == 0 {
				return
			}

			rotatedContent := readRotatedFile(t, root, paths[0])
			if rotatedContent != content {
				t.Errorf("rotated file content = %q; want %q", rotatedContent, content)
			}
		})
	}
}

func TestRotatingFileWriter_WriteRotatesTooFast(t *testing.T) {
	t.Parallel()

	root := openRoot(t)
	tempFile := createRotatingFile(t, root)
	w, err := filesystemio.NewRotatingFileWriter(rootPath, tempFile.Name(), 3, 0, filesystemio.DisabledCompressionLevel)
	if err != nil {
		t.Fatalf("NewRotatingFileWriter() error = %q", err)
	}

	if _, err = w.Write([]byte("one")); err != nil {
		t.Fatalf(`Write("one") error = %q`, err)
	}

	if _, err = w.Write([]byte("two")); err != nil {
		t.Fatalf(`Write("two") error = %q`, err)
	}

	if _, err = w.Write([]byte("three")); err != nil {
		t.Fatalf(`Write("three") error = %q`, err)
	}

	if _, err = w.Write([]byte("four")); err != nil {
		t.Fatalf(`Write("four") error = %q`, err)
	}

	if err = w.Close(); err != nil {
		t.Fatalf("Close() error = %q", err)
	}

	activeContent := readRootFile(t, root, tempFile.Name())
	if activeContent != "four" {
		t.Errorf(`active file content = %q; want "four"`, activeContent)
	}

	paths := rotatedFiles(t, root, tempFile.Name())
	pathCount := len(paths)
	if pathCount != 1 {
		t.Fatalf("rotated files count = %d; want 1", pathCount)
	}

	rotatedContent := readRootFile(t, root, paths[0])
	if rotatedContent != "three" {
		t.Errorf(`rotated file content = %q; want "three"`, rotatedContent)
	}
}

func TestRotatingFileWriter_Rotate(t *testing.T) {
	t.Parallel()

	root := openRoot(t)
	tests := map[string]struct {
		closeBeforeRotate     bool
		expectedError         error
		expectedActiveContent string
		expectedRotatedCount  int
	}{
		"Rotate": {
			closeBeforeRotate:     false,
			expectedError:         nil,
			expectedActiveContent: "",
			expectedRotatedCount:  1,
		},
		"Rotate closed writer": {
			closeBeforeRotate:     true,
			expectedError:         filesystemio.ErrFileAlreadyClosed,
			expectedActiveContent: content,
			expectedRotatedCount:  0,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			tempFile := createRotatingFile(t, root)
			w, err := filesystemio.NewRotatingFileWriter(rootPath, tempFile.Name(), contentLen+1, 0, filesystemio.DisabledCompressionLevel)
			if err != nil {
				t.Fatalf("NewRotatingFileWriter() error = %q", err)
			}

			if test.closeBeforeRotate {
				if err := w.Close(); err != nil {
					t.Fatalf("Close() error = %q", err)
				}
			}

			err = w.Rotate()
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("Rotate() error = %q; want %q", err, test.expectedError)
			}

			if err := w.Close(); err != nil {
				t.Fatalf("Close() error = %q", err)
			}

			activeContent := readRootFile(t, root, tempFile.Name())
			if activeContent != test.expectedActiveContent {
				t.Errorf("active file content = %q; want %q", activeContent, test.expectedActiveContent)
			}

			paths := rotatedFiles(t, root, tempFile.Name())
			pathCount := len(paths)
			if pathCount != test.expectedRotatedCount {
				t.Fatalf("rotated files count = %d; want %d", pathCount, test.expectedRotatedCount)
			}

			if pathCount == 0 {
				return
			}

			rotatedContent := readRootFile(t, root, paths[0])
			if rotatedContent != content {
				t.Errorf("rotated file content = %q; want %q", rotatedContent, content)
			}
		})
	}
}

func TestRotatingFileWriter_Close(t *testing.T) {
	t.Parallel()

	root := openRoot(t)
	tests := map[string]struct{ closeCount int }{
		"Close":       {closeCount: 1},
		"Close twice": {closeCount: 2},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			tempFile := createRotatingFile(t, root)
			w, err := filesystemio.NewRotatingFileWriter(rootPath, tempFile.Name(), contentLen+1, 0, filesystemio.DisabledCompressionLevel)
			if err != nil {
				t.Fatalf("NewRotatingFileWriter() error = %q", err)
			}

			for range test.closeCount {
				if err := w.Close(); err != nil {
					t.Fatalf("Close() error = %q", err)
				}
			}

			_, err = w.Write([]byte("new"))
			if !errors.Is(err, filesystemio.ErrFileAlreadyClosed) {
				t.Fatalf("Write() error = %q; want %q", err, filesystemio.ErrFileAlreadyClosed)
			}
		})
	}
}

func TestNewRotatingFileWriter(t *testing.T) {
	t.Parallel()

	root := openRoot(t)
	tests := map[string]struct {
		inputRootPath       string
		inputRelPath        func(*os.File) string
		deleteFile          bool
		expectedError       error
		expectedFileContent string
	}{
		"File exists": {
			inputRootPath:       rootPath,
			inputRelPath:        nil,
			deleteFile:          false,
			expectedError:       nil,
			expectedFileContent: content,
		},
		"File does not exist": {
			inputRootPath:       rootPath,
			inputRelPath:        nil,
			deleteFile:          true,
			expectedError:       nil,
			expectedFileContent: "",
		},
		"Root does not exist": {
			inputRootPath:       "not_exists",
			inputRelPath:        nil,
			deleteFile:          false,
			expectedError:       os.ErrNotExist,
			expectedFileContent: content,
		},
		"Directory as file": {
			inputRootPath:       rootPath,
			inputRelPath:        func(_ *os.File) string { return "." },
			deleteFile:          false,
			expectedError:       filesystemio.ErrOpenFile,
			expectedFileContent: content,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			tempFile := createRotatingFile(t, root)
			relPath := tempFile.Name()
			if test.inputRelPath != nil {
				relPath = test.inputRelPath(tempFile)
			}
			if test.deleteFile {
				fshelper.DeleteFileIfExists(t, tempFile)
			}
			w, err := filesystemio.NewRotatingFileWriter(
				test.inputRootPath,
				relPath,
				contentLen+1,
				0,
				filesystemio.DisabledCompressionLevel,
			)
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("NewRotatingFileWriter() error = %q; want %q", err, test.expectedError)
			}

			if test.expectedError != nil {
				return
			}

			if err := w.Close(); err != nil {
				t.Fatalf("Close() error = %q", err)
			}

			fileContent := readRootFile(t, root, relPath)
			if fileContent != test.expectedFileContent {
				t.Errorf("file content = %q; want %q", fileContent, test.expectedFileContent)
			}
		})
	}
}

func openRoot(t *testing.T) *os.Root {
	t.Helper()

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		t.Fatalf("cannot open root directory %q: %s", rootPath, err)
	}

	t.Cleanup(func() { _ = root.Close() })

	return root
}

func createRotatingFile(t *testing.T, root *os.Root) *os.File {
	t.Helper()

	tempFile := fshelper.CreateTempFile(t, content)
	t.Cleanup(func() {
		paths := rotatedFiles(t, root, tempFile.Name())
		for _, path := range paths {
			err := root.Remove(path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("cannot delete rotated file %q: %s", path, err)
			}
		}

		fshelper.DeleteFileIfExists(t, tempFile)
	})
	return tempFile
}

func readRootFile(t *testing.T, root *os.Root, relPath string) string {
	t.Helper()

	b, err := root.ReadFile(relPath)
	if err != nil {
		t.Fatalf("cannot read file %q: %s", relPath, err)
	}

	return string(b)
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()

	for range 100 {
		if ok() {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("condition was not met")
}

func rotatedFiles(t *testing.T, root *os.Root, relPath string) []string {
	t.Helper()

	dir := filepath.Dir(relPath)
	filename := filepath.Base(relPath)
	extension := filepath.Ext(relPath)
	pathPrefix := strings.TrimSuffix(relPath, extension) + "."
	filenamePrefix := filepath.Base(pathPrefix)
	d, err := root.Open(dir)
	if err != nil {
		t.Fatalf("cannot open directory %q: %s", dir, err)
	}

	defer func() { _ = d.Close() }()

	entries, err := d.ReadDir(0)
	if err != nil {
		t.Fatalf("cannot read directory %q: %s", dir, err)
	}

	var paths []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		entryName := entry.Name()
		if entryName == filename {
			continue
		}

		if strings.HasPrefix(entryName, filenamePrefix) {
			paths = append(paths, dir+"/"+entryName)
		}
	}
	slices.Sort(paths)
	return paths
}

func readRotatedFile(t *testing.T, root *os.Root, relPath string) string {
	t.Helper()

	if strings.HasSuffix(relPath, extensionGZIP) {
		return readGZIPFile(t, root, relPath)
	}
	return readRootFile(t, root, relPath)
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

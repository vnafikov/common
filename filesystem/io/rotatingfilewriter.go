package io

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vnafikov/common/filesystem"
	"github.com/vnafikov/common/filesystem/compress"
)

const (
	// DisabledCompressionLevel отключает создание сжатого файла.
	DisabledCompressionLevel = -3

	writeAppendCreateFlag = os.O_WRONLY | os.O_APPEND | os.O_CREATE

	timeLayout = "20060102150405"
)

var _ io.WriteCloser = (*RotatingFileWriter)(nil)

type RotatingFileWriter struct {
	rootPath             string
	relPath              string
	maxSize              int64
	maxFiles             int // Включая активный файл. 1 - оставляет только его, 0 - отключает очистку.
	gzipCompressionLevel int
	dir                  string
	filename             string
	extension            string
	filenamePrefix       string
	pathPrefix           string
	file                 *os.File
	size                 int64
	mu                   sync.Mutex
	maintenanceMu        sync.Mutex
}

func (w *RotatingFileWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return 0, fmt.Errorf("%w: %w", ErrRotatingFileWriter, ErrFileAlreadyClosed)
	}

	if w.size >= w.maxSize {
		if err := w.rotateLocked(); err != nil {
			printError(err)

			if w.file == nil {
				return 0, err
			}
		}
	}

	n, err := w.file.Write(b)
	w.size += int64(n)
	return n, err
}

func (w *RotatingFileWriter) rotateLocked() error {
	if err := w.closeLocked(); err != nil {
		return err
	}

	t := time.Now().Format(timeLayout)
	rotatedRelPath := w.pathPrefix + t + w.extension
	if err := filesystem.WithRoot(w.rootPath, func(root *os.Root) (err error) {
		if e := root.Rename(w.relPath, rotatedRelPath); e != nil {
			err = fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrRenameFile, e)
		}
		if e := w.openFile(root); e != nil {
			err = errors.Join(err, e)
		}
		return err
	}); err != nil {
		return err
	}

	go w.cleanupAndCompress(rotatedRelPath)

	return nil
}

func (w *RotatingFileWriter) closeLocked() error {
	if err := w.file.Close(); err != nil {
		err = fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrCloseFile, err)
		return err
	}

	w.file = nil
	w.size = 0
	return nil
}

func (w *RotatingFileWriter) openFile(root *os.Root) error {
	var err error
	w.size, err = filesystem.FileSize(root, w.relPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrStatFile, err)
	}

	w.file, err = root.OpenFile(w.relPath, writeAppendCreateFlag, filesystem.ModeRWUserRGroup)
	if err != nil {
		return fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrOpenFile, err)
	}
	return nil
}

func (w *RotatingFileWriter) cleanupAndCompress(rotatedRelPath string) {
	w.maintenanceMu.Lock()
	defer w.maintenanceMu.Unlock()

	if err := filesystem.WithRoot(w.rootPath, func(root *os.Root) error {
		if err := w.deleteRotatedFiles(root); err != nil {
			printError(err)
		}
		if w.gzipCompressionLevel > DisabledCompressionLevel {
			err := compress.GZIP(root, rotatedRelPath, w.gzipCompressionLevel, true)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	}); err != nil {
		printError(err)
	}
}

func (w *RotatingFileWriter) deleteRotatedFiles(root *os.Root) error {
	if w.maxFiles <= 0 {
		return nil
	}

	paths, err := w.rotatedFiles(root)
	if err != nil {
		return err
	}

	deleteCount := len(paths) - w.maxFiles + 1
	if deleteCount <= 0 {
		return nil
	}

	slices.Sort(paths)
	for _, path := range paths[:deleteCount] {
		err := root.Remove(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrDeleteFile, err)
		}
	}
	return nil
}

func (w *RotatingFileWriter) rotatedFiles(root *os.Root) (paths []string, err error) {
	dir, err := root.Open(w.dir)
	if err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrOpenDir, err)
	}
	defer func() {
		if e := dir.Close(); e != nil {
			e = fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrCloseDir, e)
			err = errors.Join(err, e)
		}
	}()

	entries, err := dir.ReadDir(0)
	if err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrRotatingFileWriter, ErrReadDir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		entryName := entry.Name()
		if entryName == w.filename {
			continue
		}

		if strings.HasPrefix(entryName, w.filenamePrefix) {
			paths = append(paths, w.dir+"/"+entryName)
		}
	}
	return paths, nil
}

func printError(err error) {
	_, _ = fmt.Fprintf(os.Stderr, "%s\n", err)
}

func (w *RotatingFileWriter) Rotate() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return fmt.Errorf("%w: %w", ErrRotatingFileWriter, ErrFileAlreadyClosed)
	}
	return w.rotateLocked()
}

func (w *RotatingFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return nil
	}
	return w.closeLocked()
}

func NewRotatingFileWriter(rootPath, relPath string, maxSize int64, maxFiles, gzipCompressionLevel int) (*RotatingFileWriter, error) {
	filename := filepath.Base(relPath)
	extension := filepath.Ext(filename)
	pathPrefix := strings.TrimSuffix(relPath, extension) + "."
	w := &RotatingFileWriter{
		rootPath:             rootPath,
		relPath:              relPath,
		maxSize:              maxSize,
		maxFiles:             maxFiles,
		gzipCompressionLevel: gzipCompressionLevel,
		dir:                  filepath.Dir(relPath),
		filename:             filename,
		extension:            extension,
		filenamePrefix:       filepath.Base(pathPrefix),
		pathPrefix:           pathPrefix,
	}
	if err := filesystem.WithRoot(rootPath, func(root *os.Root) error {
		return w.openFile(root)
	}); err != nil {
		return nil, err
	}
	return w, nil
}

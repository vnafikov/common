package compress

import (
	"errors"
	"io"
	"os"
)

const writeCreateExclusiveFlag = os.O_WRONLY | os.O_CREATE | os.O_EXCL

func Compress(
	root *os.Root,
	writer func(*os.File) (io.WriteCloser, error),
	compressedRelPath, relPath string,
	shouldDeleteSource bool,
) (err error) {
	info, err := root.Stat(relPath)
	if err != nil {
		return err
	}

	mode := info.Mode().Perm()
	f, err := root.Open(relPath)
	if err != nil {
		return err
	}
	defer func() {
		if f != nil {
			if e := f.Close(); e != nil {
				err = errors.Join(err, e)
			}
		}
	}()

	compressedFile, err := root.OpenFile(compressedRelPath, writeCreateExclusiveFlag, mode)
	if err != nil {
		return err
	}

	ok := false
	defer func() {
		if compressedFile != nil {
			if e := compressedFile.Close(); e != nil {
				err = errors.Join(err, e)
			}
		}
		if !ok {
			if e := deleteFileIfExists(root, compressedRelPath); e != nil {
				err = errors.Join(err, e)
			}
		}
	}()

	w, err := writer(compressedFile)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, f)
	e := w.Close()
	if err := errors.Join(err, e); err != nil {
		return err
	}

	err = compressedFile.Close()
	compressedFile = nil
	if err != nil {
		return err
	}

	err = f.Close()
	f = nil
	if err != nil {
		return err
	}

	ok = true
	if shouldDeleteSource {
		return deleteFileIfExists(root, relPath)
	}
	return nil
}

func deleteFileIfExists(root *os.Root, relPath string) error {
	err := root.Remove(relPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

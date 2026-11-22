package compress

import (
	"compress/gzip"
	"io"
	"os"
)

const extensionGZIP = ".gz"

func GZIP(root *os.Root, relPath string, level int, shouldDeleteSource bool) error {
	gzipRelPath := relPath + extensionGZIP
	return Compress(root, func(compressedFile *os.File) (io.WriteCloser, error) {
		return gzip.NewWriterLevel(compressedFile, level)
	}, gzipRelPath, relPath, shouldDeleteSource)
}

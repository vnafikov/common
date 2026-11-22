package unionfs

import (
	"io"
	"io/fs"
)

var _ fs.ReadDirFile = (*dirFile)(nil)

type dirFile struct {
	fs.File
	ufs     FS
	path    string
	entries []fs.DirEntry
	offset  int
}

func (df *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if df.entries == nil {
		var err error
		if df.entries, err = df.ufs.ReadDir(df.path); err != nil {
			return nil, err
		}
	}

	entryCount := len(df.entries)
	if n <= 0 {
		entries := df.entries[df.offset:]
		df.offset = entryCount
		return entries, nil
	}
	if df.offset >= entryCount {
		return nil, io.EOF
	}

	nextOffset := min(df.offset+n, entryCount)
	entries := df.entries[df.offset:nextOffset]
	df.offset = nextOffset
	if df.offset >= entryCount {
		return entries, io.EOF
	}
	return entries, nil
}

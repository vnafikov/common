package unionfs_test

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/vnafikov/common/filesystem/unionfs"
)

var fsWithFileInsteadDir = fstest.MapFS{
	"dir": &fstest.MapFile{Data: []byte("fsWithFileInsteadDir")},
}

func TestDirFile_ReadDir_FSReadDirError(t *testing.T) {
	t.Parallel()

	ufs := unionfs.FS{fs1, fs2, fs3, fsWithFileInsteadDir}
	file, err := ufs.Open("dir")
	if err != nil {
		t.Fatalf(`Open("dir") error = %q`, err)
	}

	dirFile, ok := file.(fs.ReadDirFile)
	if !ok {
		t.Fatal("type assertion to fs.ReadDirFile failed")
	}

	if _, err := dirFile.ReadDir(0); err == nil {
		t.Error("ReadDir(0) expected error, got nil")
	}
}

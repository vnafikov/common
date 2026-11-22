package unionfs_test

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/vnafikov/common/filesystem/unionfs"
)

const (
	fs1Data = "fs1"
	fs2Data = "fs2"
	fs3Data = "fs3"
)

var (
	fs1 = fstest.MapFS{
		"dir/file.txt": &fstest.MapFile{Data: []byte(fs1Data)},
	}
	fs2 = fstest.MapFS{
		"dir/file.txt":     &fstest.MapFile{Data: []byte(fs2Data)},
		"fs2_dir/file.txt": &fstest.MapFile{Data: []byte(fs2Data)},
	}
	fs3 = fstest.MapFS{
		"dir/file.txt":     &fstest.MapFile{Data: []byte(fs3Data)},
		"dir/fs3_file.txt": &fstest.MapFile{Data: []byte(fs3Data)},
		"fs3_empty_dir":    &fstest.MapFile{Mode: fs.ModeDir},
	}
	unionFS = unionfs.FS{fs1, fs2, fs3}
)

type mockFS struct{}

func (mockFS) Open(path string) (fs.File, error) {
	if path == "error_dir" {
		return new(fileWithStatError), nil
	}

	emptyFS := fstest.MapFS{}
	return emptyFS.Open(path)
}

func (mfs mockFS) Sub(path string) (fs.FS, error) {
	if path == "no_dir" {
		return nil, fs.ErrNotExist
	}
	return mfs, nil
}

type fileWithStatError struct {
	fs.File
}

func (*fileWithStatError) Stat() (fs.FileInfo, error) {
	return nil, fs.ErrPermission
}

func TestFS(t *testing.T) {
	t.Parallel()

	if err := fstest.TestFS(
		unionFS,
		"dir",
		"dir/file.txt",
		"dir/fs3_file.txt",
		"fs2_dir",
		"fs2_dir/file.txt",
		"fs3_empty_dir",
	); err != nil {
		t.Error(err)
	}
}

func TestFS_Open_FileStatError(t *testing.T) {
	t.Parallel()

	ufs := unionfs.FS{fs1, fs2, fs3, mockFS{}}
	if _, err := ufs.Open("error_dir"); err == nil {
		t.Error(`Open("error_dir") expected error, got nil`)
	}
}

func TestFS_ReadFile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        string
		isErrorExpected bool
	}{
		"dir/file.txt from FS1":     {input: "dir/file.txt", expected: fs1Data, isErrorExpected: false},
		"dir/fs3_file.txt from FS3": {input: "dir/fs3_file.txt", expected: fs3Data, isErrorExpected: false},
		"fs2_dir/file.txt from FS2": {input: "fs2_dir/file.txt", expected: fs2Data, isErrorExpected: false},
		"File does not exist":       {input: "no_file", expected: "", isErrorExpected: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			data, err := unionFS.ReadFile(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadFile(%q) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("ReadFile(%q) expected error, got nil", test.input)
			}

			result := string(data)
			if result != test.expected {
				t.Errorf("ReadFile(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}

func TestFS_ReadDir(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        []string
		isErrorExpected bool
	}{
		"dir":                      {input: "dir", expected: []string{"file.txt", "fs3_file.txt"}, isErrorExpected: false},
		"fs2_dir":                  {input: "fs2_dir", expected: []string{"file.txt"}, isErrorExpected: false},
		"fs3_empty_dir":            {input: "fs3_empty_dir", expected: []string{}, isErrorExpected: false},
		"Directory does not exist": {input: "no_dir", expected: nil, isErrorExpected: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			entries, err := unionFS.ReadDir(test.input)
			if err != nil {
				if test.isErrorExpected {
					return
				}

				t.Fatalf("ReadDir(%q) error = %q", test.input, err)
			}

			if test.isErrorExpected {
				t.Fatalf("ReadDir(%q) expected error, got nil", test.input)
			}

			result := make([]string, len(entries))
			for i, entry := range entries {
				result[i] = entry.Name()
			}
			if !slices.Equal(result, test.expected) {
				t.Errorf("ReadDir(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}

func TestFS_Stat(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        string
		isErrorExpected bool
	}{
		"dir/file.txt from FS1": {input: "dir/file.txt", expected: "file.txt", isErrorExpected: false},
		"File does not exist":   {input: "no_file", expected: "", isErrorExpected: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			info, err := unionFS.Stat(test.input)
			if err != nil {
				if test.isErrorExpected {
					return
				}

				t.Fatalf("Stat(%q) error = %q", test.input, err)
			}

			if test.isErrorExpected {
				t.Fatalf("Stat(%q) expected error, got nil", test.input)
			}

			result := info.Name()
			if result != test.expected {
				t.Errorf("Stat(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}

func TestFS_Sub(t *testing.T) {
	t.Parallel()

	ufs := unionfs.FS{mockFS{}}
	tests := map[string]struct {
		input           string
		expected        []string
		isErrorExpected bool
	}{
		"Invalid directory": {input: "..", expected: nil, isErrorExpected: true},
		"Directory does not exist and Sub tries to open it": {input: "no_dir", expected: nil, isErrorExpected: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			fsys, err := ufs.Sub(test.input)
			if err != nil {
				if test.isErrorExpected {
					return
				}

				t.Fatalf("Sub(%q) error = %q", test.input, err)
			}

			if test.isErrorExpected {
				t.Fatalf("Sub(%q) expected error, got nil", test.input)
			}

			for _, file := range test.expected {
				if _, err := fsys.Open(file); err != nil {
					t.Errorf("Open(%q) error = %q", file, err)
				}
			}
		})
	}
}

package filesystem_test

import (
	"os"
	"testing"

	"github.com/vnafikov/common/filesystem"
	"github.com/vnafikov/common/test/helpers/fshelper"
)

const (
	rootPath = "."
	content  = "content"
)

func TestSize(t *testing.T) {
	t.Parallel()

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		t.Fatalf("cannot open root directory %q: %s", rootPath, err)
	}

	t.Cleanup(func() { _ = root.Close() })

	tempFile := fshelper.CreateTempFile(t, content)
	t.Cleanup(func() { fshelper.DeleteFile(t, tempFile) })

	tests := map[string]struct {
		input           string
		expected        int64
		isErrorExpected bool
	}{
		"File exists":         {input: tempFile.Name(), expected: int64(len(content)), isErrorExpected: false},
		"File does not exist": {input: "no_file", expected: 0, isErrorExpected: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result, err := filesystem.FileSize(root, test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("FileSize(root, %q) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("FileSize(root, %q) expected error, got nil", test.input)
			}

			if result != test.expected {
				t.Errorf("FileSize(root, %q) = %d; want %d", test.input, result, test.expected)
			}
		})
	}
}

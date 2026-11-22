package filesystem_test

import (
	"errors"
	"os"
	"testing"

	"github.com/vnafikov/common/filesystem"
)

func TestWithRoot(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputRootPath   string
		inputHandle     func(*os.Root) error
		isErrorExpected bool
	}{
		"Root exists": {
			inputRootPath:   ".",
			inputHandle:     func(_ *os.Root) error { return nil },
			isErrorExpected: false,
		},
		"Root does not exist": {
			inputRootPath:   "unreadable",
			inputHandle:     func(_ *os.Root) error { return nil },
			isErrorExpected: true,
		},
		"Handle returns error": {
			inputRootPath:   ".",
			inputHandle:     func(_ *os.Root) error { return errors.New("handle error") },
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			err := filesystem.WithRoot(test.inputRootPath, test.inputHandle)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("WithRoot() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("WithRoot() expected error, got nil")
			}
		})
	}
}

package stacktrace_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/vnafikov/common/stacktrace"
)

func TestPanicMessage(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputErr             any
		inputSkipFramesCount int
		expectedPrefix       string
		expectedStackPart    string
	}{
		"No skipped frames": {
			inputErr:             errors.New("test error"),
			inputSkipFramesCount: 0,
			expectedPrefix:       "panic: test error\n\ngoroutine ",
			expectedStackPart:    "runtime/debug.Stack()",
		},
		"Internal frames skipped": {
			inputErr:             "test panic",
			inputSkipFramesCount: 2,
			expectedPrefix:       "panic: test panic\n\ngoroutine ",
			expectedStackPart:    "stacktrace_test.TestPanicMessage",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := stacktrace.PanicMessage(test.inputErr, test.inputSkipFramesCount)
			if !strings.HasPrefix(result, test.expectedPrefix) {
				t.Errorf("PanicMessage() = %q; want prefix %q", result, test.expectedPrefix)
			}
			if !strings.Contains(result, test.expectedStackPart) {
				t.Errorf("PanicMessage() = %q; want stack part %q", result, test.expectedStackPart)
			}
		})
	}
}

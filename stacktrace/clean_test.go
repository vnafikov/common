package stacktrace_test

import (
	"testing"

	"github.com/vnafikov/common/stacktrace"
)

var input = []byte(`goroutine 1 [running]:
runtime/debug.Stack()
	/usr/local/go/src/runtime/debug/stack.go:26 +0x5e
example.firstWrapper()
	/example/first.go:10 +0x20
example.secondWrapper()
	/example/second.go:20 +0x30
example.handle()
	/example/handle.go:30 +0x40
`)

func TestClean(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		skipFramesCount int
		expected        string
	}{
		"No skipped frames": {
			skipFramesCount: 0,
			expected:        string(input),
		},
		"One skipped frame": {
			skipFramesCount: 1,
			expected: `goroutine 1 [running]:
example.firstWrapper()
	/example/first.go:10 +0x20
example.secondWrapper()
	/example/second.go:20 +0x30
example.handle()
	/example/handle.go:30 +0x40
`,
		},
		"Multiple skipped frames": {
			skipFramesCount: 3,
			expected: `goroutine 1 [running]:
example.handle()
	/example/handle.go:30 +0x40
`,
		},
		"All frames skipped": {
			skipFramesCount: 4,
			expected:        "goroutine 1 [running]:\n",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := stacktrace.Clean(input, test.skipFramesCount)
			if result != test.expected {
				t.Errorf("Clean() = %q; want %q", result, test.expected)
			}
		})
	}
}

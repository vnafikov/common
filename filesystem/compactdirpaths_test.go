package filesystem_test

import (
	"slices"
	"testing"

	"github.com/vnafikov/common/filesystem"
)

func TestCompactDirPaths(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    []string
		expected []string
	}{
		"Nil": {
			input:    nil,
			expected: nil,
		},
		"Empty": {
			input:    []string{},
			expected: []string{},
		},
		"Single path": {
			input:    []string{"a/b"},
			expected: []string{"a/b"},
		},
		"Duplicate paths": {
			input:    []string{"a/b", "a/b", "a/b"},
			expected: []string{"a/b"},
		},
		"Parent deleted when child exists": {
			input:    []string{"a/b", "a/b/c"},
			expected: []string{"a/b/c"},
		},
		"Keep deepest nested path": {
			input:    []string{"a/b", "a/b/c", "a/b/c/d"},
			expected: []string{"a/b/c/d"},
		},
		"Multiple independent branches": {
			input:    []string{"a/b", "a/b/c", "x/y", "x/y/z"},
			expected: []string{"a/b/c", "x/y/z"},
		},
		"Do not treat similar prefix as child": {
			input:    []string{"a/b", "a/bc", "a/b/c"},
			expected: []string{"a/b/c", "a/bc"},
		},
		"Unsorted input": {
			input:    []string{"x/y/z", "a/b/c", "x/y", "a/b"},
			expected: []string{"a/b/c", "x/y/z"},
		},
		"Duplicates and parents mixed": {
			input:    []string{"a/b", "a/b/c", "a/b", "a/b/c/d", "x/y", "x/y"},
			expected: []string{"a/b/c/d", "x/y"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := filesystem.CompactDirPaths(test.input)
			if !slices.Equal(result, test.expected) {
				t.Errorf("CompactDirPaths(%+v) = %+v; want %+v", test.input, result, test.expected)
			}
		})
	}
}

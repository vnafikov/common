package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/types/nullable"
)

func TestInt64_Scan(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           any
		expected        nullable.Int64
		isErrorExpected bool
	}{
		"nil": {
			input:           nil,
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: false,
		},
		"bool": {
			input:           true,
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"float64": {
			input:           64.1,
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"float32": {
			input:           float32(32),
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"int64": {
			input:           int64(64),
			expected:        nullable.Int64{Int64: 64, IsValid: true},
			isErrorExpected: false,
		},
		"int32": {
			input:           int32(32),
			expected:        nullable.Int64{Int64: 32, IsValid: true},
			isErrorExpected: false,
		},
		"int16": {
			input:           int16(16),
			expected:        nullable.Int64{Int64: 16, IsValid: true},
			isErrorExpected: false,
		},
		"int8": {
			input:           int8(8),
			expected:        nullable.Int64{Int64: 8, IsValid: true},
			isErrorExpected: false,
		},
		"int": {
			input:           9223372036854775807,
			expected:        nullable.Int64{Int64: 9223372036854775807, IsValid: true},
			isErrorExpected: false,
		},
		"string": {
			input:           "11",
			expected:        nullable.Int64{Int64: 11, IsValid: true},
			isErrorExpected: false,
		},
		"string, but not a number": {
			input:           "text",
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"[]byte": {
			input:           []byte("12"),
			expected:        nullable.Int64{Int64: 12, IsValid: true},
			isErrorExpected: false,
		},
		"[]byte, but not a number": {
			input:           []byte("content"),
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"time": {
			input:           parsedTimestamp,
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"unknown type": {
			input:           struct{}{},
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			i := nullable.Int64{Int64: 1, IsValid: true}
			err := i.Scan(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Scan(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Scan(%+v) expected error, got nil", test.input)
			}

			if i != test.expected {
				t.Errorf("Scan(%+v) = %+v; want %+v", test.input, i, test.expected)
			}
		})
	}
}

func TestInt64_Value(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int64
		expected any
	}{
		"Valid": {
			input:    nullable.Int64{Int64: 15, IsValid: true},
			expected: int64(15),
		},
		"Invalid": {
			input:    nullable.Int64{Int64: 0, IsValid: false},
			expected: nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result, err := test.input.Value()
			if err != nil {
				t.Fatalf("Value() error = %q", err)
			}

			if result != test.expected {
				t.Errorf("Value() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/types/nullable"
)

func TestFloat64_Scan(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           any
		expected        nullable.Float64
		isErrorExpected bool
	}{
		"nil": {
			input:           nil,
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: false,
		},
		"bool": {
			input:           true,
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"float64": {
			input:           64.1,
			expected:        nullable.Float64{Float64: 64.1, IsValid: true},
			isErrorExpected: false,
		},
		"float32": {
			input:           float32(32),
			expected:        nullable.Float64{Float64: 32, IsValid: true},
			isErrorExpected: false,
		},
		"int64": {
			input:           int64(64),
			expected:        nullable.Float64{Float64: 64, IsValid: true},
			isErrorExpected: false,
		},
		"int32": {
			input:           int32(32),
			expected:        nullable.Float64{Float64: 32, IsValid: true},
			isErrorExpected: false,
		},
		"int16": {
			input:           int16(16),
			expected:        nullable.Float64{Float64: 16, IsValid: true},
			isErrorExpected: false,
		},
		"int8": {
			input:           int8(8),
			expected:        nullable.Float64{Float64: 8, IsValid: true},
			isErrorExpected: false,
		},
		"int": {
			input:           123456789012345,
			expected:        nullable.Float64{Float64: 123456789012345, IsValid: true},
			isErrorExpected: false,
		},
		"string": {
			input:           "11.2",
			expected:        nullable.Float64{Float64: 11.2, IsValid: true},
			isErrorExpected: false,
		},
		"string, but not a number": {
			input:           "text",
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"[]byte": {
			input:           []byte("12.3"),
			expected:        nullable.Float64{Float64: 12.3, IsValid: true},
			isErrorExpected: false,
		},
		"[]byte, but not a number": {
			input:           []byte("content"),
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"time": {
			input:           parsedTimestamp,
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"unknown type": {
			input:           struct{}{},
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			f := nullable.Float64{Float64: 1, IsValid: true}
			err := f.Scan(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Scan(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Scan(%+v) expected error, got nil", test.input)
			}

			if f != test.expected {
				t.Errorf("Scan(%+v) = %+v; want %+v", test.input, f, test.expected)
			}
		})
	}
}

func TestFloat64_Value(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected any
	}{
		"Valid": {
			input:    nullable.Float64{Float64: 15.7, IsValid: true},
			expected: 15.7,
		},
		"Invalid": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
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

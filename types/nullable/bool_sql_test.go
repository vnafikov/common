package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/types/nullable"
)

func TestBool_Scan(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           any
		expected        nullable.Bool
		isErrorExpected bool
	}{
		"nil": {
			input:           nil,
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: false,
		},
		"bool": {
			input:           true,
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"float64": {
			input:           1.0,
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
		"float32": {
			input:           float32(1),
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
		"int64": {
			input:           int64(1),
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"int32": {
			input:           int32(1),
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"int16": {
			input:           int16(1),
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"int8": {
			input:           int8(1),
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"int": {
			input:           1,
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"string": {
			input:           "True",
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"string, but not a bool": {
			input:           "text",
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
		"[]byte": {
			input:           []byte("True"),
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"[]byte, but not a bool": {
			input:           []byte("content"),
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
		"time": {
			input:           parsedTimestamp,
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
		"unknown type": {
			input:           struct{}{},
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			b := nullable.Bool{Bool: true, IsValid: true}
			err := b.Scan(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Scan(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Scan(%+v) expected error, got nil", test.input)
			}

			if b != test.expected {
				t.Errorf("Scan(%+v) = %+v; want %+v", test.input, b, test.expected)
			}
		})
	}
}

func TestBool_Value(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected any
	}{
		"Valid": {
			input:    nullable.Bool{Bool: true, IsValid: true},
			expected: true,
		},
		"Invalid": {
			input:    nullable.Bool{Bool: false, IsValid: false},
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

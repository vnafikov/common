package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/types/nullable"
)

func TestString_Scan(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           any
		expected        nullable.String
		isErrorExpected bool
	}{
		"nil": {
			input:           nil,
			expected:        nullable.String{String: "", IsValid: false},
			isErrorExpected: false,
		},
		"bool": {
			input:           true,
			expected:        nullable.String{String: "true", IsValid: true},
			isErrorExpected: false,
		},
		"float64": {
			input:           64.1,
			expected:        nullable.String{String: "64.1", IsValid: true},
			isErrorExpected: false,
		},
		"float32": {
			input:           float32(32.1),
			expected:        nullable.String{String: "32.1", IsValid: true},
			isErrorExpected: false,
		},
		"int64": {
			input:           int64(64),
			expected:        nullable.String{String: "64", IsValid: true},
			isErrorExpected: false,
		},
		"int32": {
			input:           int32(32),
			expected:        nullable.String{String: "32", IsValid: true},
			isErrorExpected: false,
		},
		"int16": {
			input:           int16(16),
			expected:        nullable.String{String: "16", IsValid: true},
			isErrorExpected: false,
		},
		"int8": {
			input:           int8(8),
			expected:        nullable.String{String: "8", IsValid: true},
			isErrorExpected: false,
		},
		"int": {
			input:           123456789012345,
			expected:        nullable.String{String: "123456789012345", IsValid: true},
			isErrorExpected: false,
		},
		"string": {
			input:           "Lorem Ipsum",
			expected:        nullable.String{String: "Lorem Ipsum", IsValid: true},
			isErrorExpected: false,
		},
		"[]byte": {
			input:           []byte("Lorem Ipsum"),
			expected:        nullable.String{String: "Lorem Ipsum", IsValid: true},
			isErrorExpected: false,
		},
		"time": {
			input:           parsedTimestamp,
			expected:        nullable.String{String: timestamp, IsValid: true},
			isErrorExpected: false,
		},
		"unknown type": {
			input:           struct{}{},
			expected:        nullable.String{String: "", IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			s := nullable.String{String: "text", IsValid: true}
			err := s.Scan(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Scan(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Scan(%+v) expected error, got nil", test.input)
			}

			if s != test.expected {
				t.Errorf("Scan(%+v) = %+v; want %+v", test.input, s, test.expected)
			}
		})
	}
}

func TestString_Value(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.String
		expected any
	}{
		"Valid": {
			input:    nullable.String{String: "Lorem Ipsum", IsValid: true},
			expected: "Lorem Ipsum",
		},
		"Invalid": {
			input:    nullable.String{String: "", IsValid: false},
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

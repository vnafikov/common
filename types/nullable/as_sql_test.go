package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/types/nullable"
)

func TestAs_Scan(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           any
		expected        nullable.As[string]
		isErrorExpected bool
	}{
		"nil": {
			input:           nil,
			expected:        nullable.As[string]{V: "", IsValid: false},
			isErrorExpected: false,
		},
		"bool": {
			input:           true,
			expected:        nullable.As[string]{V: "true", IsValid: true},
			isErrorExpected: false,
		},
		"float64": {
			input:           64.1,
			expected:        nullable.As[string]{V: "64.1", IsValid: true},
			isErrorExpected: false,
		},
		"float32": {
			input:           float32(32.1),
			expected:        nullable.As[string]{V: "32.1", IsValid: true},
			isErrorExpected: false,
		},
		"int64": {
			input:           int64(64),
			expected:        nullable.As[string]{V: "64", IsValid: true},
			isErrorExpected: false,
		},
		"int32": {
			input:           int32(32),
			expected:        nullable.As[string]{V: "32", IsValid: true},
			isErrorExpected: false,
		},
		"int16": {
			input:           int16(16),
			expected:        nullable.As[string]{V: "16", IsValid: true},
			isErrorExpected: false,
		},
		"int8": {
			input:           int8(8),
			expected:        nullable.As[string]{V: "8", IsValid: true},
			isErrorExpected: false,
		},
		"int": {
			input:           123456789012345,
			expected:        nullable.As[string]{V: "123456789012345", IsValid: true},
			isErrorExpected: false,
		},
		"string": {
			input:           "Lorem Ipsum",
			expected:        nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
			isErrorExpected: false,
		},
		"[]byte": {
			input:           []byte("Lorem Ipsum"),
			expected:        nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
			isErrorExpected: false,
		},
		"time": {
			input:           parsedTimestamp,
			expected:        nullable.As[string]{V: timestamp, IsValid: true},
			isErrorExpected: false,
		},
		"unknown type": {
			input:           struct{}{},
			expected:        nullable.As[string]{V: "", IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			as := nullable.As[string]{V: "text", IsValid: true}
			err := as.Scan(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Scan(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Scan(%+v) expected error, got nil", test.input)
			}

			if as != test.expected {
				t.Errorf("Scan(%+v) = %+v; want %+v", test.input, as, test.expected)
			}
		})
	}
}

func TestAs_Value(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.As[string]
		expected any
	}{
		"Valid": {
			input:    nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
			expected: "Lorem Ipsum",
		},
		"Invalid": {
			input:    nullable.As[string]{V: "", IsValid: false},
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

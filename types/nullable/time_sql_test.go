package nullable_test

import (
	"testing"
	"time"

	"github.com/vnafikov/common/types/nullable"
)

func TestTime_Scan(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           any
		expected        nullable.Time
		isErrorExpected bool
	}{
		"nil": {
			input:           nil,
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: false,
		},
		"bool": {
			input:           true,
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"float64": {
			input:           64.1,
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"float32": {
			input:           float32(32.1),
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"int64": {
			input:           int64(64),
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"int32": {
			input:           int32(32),
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"int16": {
			input:           int16(16),
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"int8": {
			input:           int8(8),
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"int": {
			input:           123456789012345,
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"string": {
			input:           timestamp,
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"[]byte": {
			input:           []byte(timestamp),
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"time": {
			input:           parsedTimestamp,
			expected:        nullable.Time{Time: parsedTimestamp, IsValid: true},
			isErrorExpected: false,
		},
		"unknown type": {
			input:           struct{}{},
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			nt := nullable.Time{Time: parsedTimestamp, IsValid: true}
			err := nt.Scan(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Scan(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Scan(%+v) expected error, got nil", test.input)
			}

			if nt != test.expected {
				t.Errorf("Scan(%+v) = %+v; want %+v", test.input, nt, test.expected)
			}
		})
	}
}

func TestTime_Value(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected any
	}{
		"Valid": {
			input:    nullable.Time{Time: parsedTimestamp, IsValid: true},
			expected: parsedTimestamp,
		},
		"Invalid": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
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

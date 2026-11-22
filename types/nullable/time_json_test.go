package nullable_test

import (
	"encoding/json/v2"
	"strconv"
	"testing"
	"time"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

var quotedTimestamp = strconv.Quote(timestamp)

func TestTime_IsZero(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected bool
	}{
		"Null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: true,
		},
		"Explicit null": {
			input: func() nullable.Time {
				tm := nullable.Time{Time: time.Time{}, IsValid: false}
				structhelper.SetUnexportedField(t, &tm, "isExplicitNull", true)
				return tm
			}(),
			expected: false,
		},
		"Valid value": {
			input:    nullable.Time{Time: time.Time{}, IsValid: true},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := test.input.IsZero()
			if result != test.expected {
				t.Errorf("IsZero() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestTime_UnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        nullable.Time
		isErrorExpected bool
	}{
		"Valid time": {
			input:           quotedTimestamp,
			expected:        nullable.Time{Time: parsedTimestamp, IsValid: true},
			isErrorExpected: false,
		},
		"Null value": {
			input: "null",
			expected: func() nullable.Time {
				nt := nullable.Time{Time: time.Time{}, IsValid: false}
				structhelper.SetUnexportedField(t, &nt, "isExplicitNull", true)
				return nt
			}(),
			isErrorExpected: false,
		},
		"Invalid JSON": {
			input:           `"invalid"`,
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
		"Invalid JSON null": {
			input:           "n",
			expected:        nullable.Time{Time: time.Time{}, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			nt := nullable.Time{Time: parsedTimestamp, IsValid: true}
			err := json.Unmarshal([]byte(test.input), &nt)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("json.Unmarshal() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("json.Unmarshal() expected error, got nil")
			}

			if nt != test.expected {
				t.Errorf("json.Unmarshal() = %+v; want %+v", nt, test.expected)
			}
		})
	}
}

func TestTime_MarshalJSONTo(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected string
	}{
		"Valid time": {
			input:    nullable.Time{Time: parsedTimestamp, IsValid: true},
			expected: quotedTimestamp,
		},
		"Null value": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: "null",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			b, err := json.Marshal(test.input)
			if err != nil {
				t.Fatalf("json.Marshal() error = %q", err)
			}

			result := string(b)
			if result != test.expected {
				t.Errorf("json.Marshal() = %q; want %q", result, test.expected)
			}
		})
	}
}

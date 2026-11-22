package nullable_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestInt64_IsZero(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int64
		expected bool
	}{
		"Null": {
			input:    nullable.Int64{Int64: 0, IsValid: false},
			expected: true,
		},
		"Explicit null": {
			input: func() nullable.Int64 {
				i := nullable.Int64{Int64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
			}(),
			expected: false,
		},
		"Valid value": {
			input:    nullable.Int64{Int64: 0, IsValid: true},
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

func TestInt64_UnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        nullable.Int64
		isErrorExpected bool
	}{
		"Valid int": {
			input:           "15",
			expected:        nullable.Int64{Int64: 15, IsValid: true},
			isErrorExpected: false,
		},
		"Null value": {
			input: "null",
			expected: func() nullable.Int64 {
				i := nullable.Int64{Int64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
			}(),
			isErrorExpected: false,
		},
		"Invalid JSON": {
			input:           `"invalid"`,
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"Invalid JSON null": {
			input:           "n",
			expected:        nullable.Int64{Int64: 0, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			i := nullable.Int64{Int64: 1, IsValid: true}
			err := json.Unmarshal([]byte(test.input), &i)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("json.Unmarshal() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("json.Unmarshal() expected error, got nil")
			}

			if i != test.expected {
				t.Errorf("json.Unmarshal() = %+v; want %+v", i, test.expected)
			}
		})
	}
}

func TestInt64_MarshalJSONTo(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int64
		expected string
	}{
		"Valid int": {
			input:    nullable.Int64{Int64: 15, IsValid: true},
			expected: "15",
		},
		"Null value": {
			input:    nullable.Int64{Int64: 0, IsValid: false},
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

package nullable_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestBool_IsZero(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected bool
	}{
		"Null": {
			input:    nullable.Bool{Bool: false, IsValid: false},
			expected: true,
		},
		"Explicit null": {
			input: func() nullable.Bool {
				b := nullable.Bool{Bool: false, IsValid: false}
				structhelper.SetUnexportedField(t, &b, "isExplicitNull", true)
				return b
			}(),
			expected: false,
		},
		"Valid value": {
			input:    nullable.Bool{Bool: false, IsValid: true},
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

func TestBool_UnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        nullable.Bool
		isErrorExpected bool
	}{
		"Valid bool true": {
			input:           "true",
			expected:        nullable.Bool{Bool: true, IsValid: true},
			isErrorExpected: false,
		},
		"Valid bool false": {
			input:           "false",
			expected:        nullable.Bool{Bool: false, IsValid: true},
			isErrorExpected: false,
		},
		"Null value": {
			input: "null",
			expected: func() nullable.Bool {
				b := nullable.Bool{Bool: false, IsValid: false}
				structhelper.SetUnexportedField(t, &b, "isExplicitNull", true)
				return b
			}(),
			isErrorExpected: false,
		},
		"Invalid JSON": {
			input:           `"invalid"`,
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
		"Invalid JSON null": {
			input:           "n",
			expected:        nullable.Bool{Bool: false, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			b := nullable.Bool{Bool: true, IsValid: true}
			err := json.Unmarshal([]byte(test.input), &b)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("json.Unmarshal() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("json.Unmarshal() expected error, got nil")
			}

			if b != test.expected {
				t.Errorf("json.Unmarshal() = %+v; want %+v", b, test.expected)
			}
		})
	}
}

func TestBool_MarshalJSONTo(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected string
	}{
		"Valid bool true": {
			input:    nullable.Bool{Bool: true, IsValid: true},
			expected: "true",
		},
		"Valid bool false": {
			input:    nullable.Bool{Bool: false, IsValid: true},
			expected: "false",
		},
		"Null value": {
			input:    nullable.Bool{Bool: false, IsValid: false},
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

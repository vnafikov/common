package nullable_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestString_IsZero(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.String
		expected bool
	}{
		"Null": {
			input:    nullable.String{String: "", IsValid: false},
			expected: true,
		},
		"Explicit null": {
			input: func() nullable.String {
				s := nullable.String{String: "", IsValid: false}
				structhelper.SetUnexportedField(t, &s, "isExplicitNull", true)
				return s
			}(),
			expected: false,
		},
		"Valid value": {
			input:    nullable.String{String: "", IsValid: true},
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

func TestString_UnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        nullable.String
		isErrorExpected bool
	}{
		"Valid string": {
			input:           `"Lorem Ipsum"`,
			expected:        nullable.String{String: "Lorem Ipsum", IsValid: true},
			isErrorExpected: false,
		},
		"Null value": {
			input: "null",
			expected: func() nullable.String {
				s := nullable.String{String: "", IsValid: false}
				structhelper.SetUnexportedField(t, &s, "isExplicitNull", true)
				return s
			}(),
			isErrorExpected: false,
		},
		"Invalid JSON": {
			input:           "0",
			expected:        nullable.String{String: "", IsValid: false},
			isErrorExpected: true,
		},
		"Invalid JSON null": {
			input:           "n",
			expected:        nullable.String{String: "", IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			s := nullable.String{String: "text", IsValid: true}
			err := json.Unmarshal([]byte(test.input), &s)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("json.Unmarshal() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("json.Unmarshal() expected error, got nil")
			}

			if s != test.expected {
				t.Errorf("json.Unmarshal() = %+v; want %+v", s, test.expected)
			}
		})
	}
}

func TestString_MarshalJSONTo(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.String
		expected string
	}{
		"Valid string": {
			input:    nullable.String{String: "Lorem Ipsum", IsValid: true},
			expected: `"Lorem Ipsum"`,
		},
		"Null value": {
			input:    nullable.String{String: "", IsValid: false},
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

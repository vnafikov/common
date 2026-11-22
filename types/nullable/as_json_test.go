package nullable_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestAs_IsZero(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.As[string]
		expected bool
	}{
		"Null": {
			input:    nullable.As[string]{V: "", IsValid: false},
			expected: true,
		},
		"Explicit null": {
			input: func() nullable.As[string] {
				as := nullable.As[string]{V: "", IsValid: false}
				structhelper.SetUnexportedField(t, &as, "isExplicitNull", true)
				return as
			}(),
			expected: false,
		},
		"Valid value": {
			input:    nullable.As[string]{V: "", IsValid: true},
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

func TestAs_UnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        nullable.As[string]
		isErrorExpected bool
	}{
		"Valid string": {
			input:           `"Lorem Ipsum"`,
			expected:        nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
			isErrorExpected: false,
		},
		"Null value": {
			input: "null",
			expected: func() nullable.As[string] {
				as := nullable.As[string]{V: "", IsValid: false}
				structhelper.SetUnexportedField(t, &as, "isExplicitNull", true)
				return as
			}(),
			isErrorExpected: false,
		},
		"Invalid JSON": {
			input:           "0",
			expected:        nullable.As[string]{V: "", IsValid: false},
			isErrorExpected: true,
		},
		"Invalid JSON null": {
			input:           "n",
			expected:        nullable.As[string]{V: "", IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			as := nullable.As[string]{V: "text", IsValid: true}
			err := json.Unmarshal([]byte(test.input), &as)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("json.Unmarshal() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("json.Unmarshal() expected error, got nil")
			}

			if as != test.expected {
				t.Errorf("json.Unmarshal() = %+v; want %+v", as, test.expected)
			}
		})
	}
}

func TestAs_MarshalJSONTo(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.As[string]
		expected string
	}{
		"Valid string": {
			input:    nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
			expected: `"Lorem Ipsum"`,
		},
		"Null value": {
			input:    nullable.As[string]{V: "", IsValid: false},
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

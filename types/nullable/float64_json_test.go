package nullable_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestFloat64_IsZero(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected bool
	}{
		"Null": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
			expected: true,
		},
		"Explicit null": {
			input: func() nullable.Float64 {
				f := nullable.Float64{Float64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &f, "isExplicitNull", true)
				return f
			}(),
			expected: false,
		},
		"Valid value": {
			input:    nullable.Float64{Float64: 0, IsValid: true},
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

func TestFloat64_UnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        nullable.Float64
		isErrorExpected bool
	}{
		"Valid float64": {
			input:           "3.14",
			expected:        nullable.Float64{Float64: 3.14, IsValid: true},
			isErrorExpected: false,
		},
		"Null value": {
			input: "null",
			expected: func() nullable.Float64 {
				f := nullable.Float64{Float64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &f, "isExplicitNull", true)
				return f
			}(),
			isErrorExpected: false,
		},
		"Invalid JSON": {
			input:           `"invalid"`,
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
		"Invalid JSON null": {
			input:           "n",
			expected:        nullable.Float64{Float64: 0, IsValid: false},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			f := nullable.Float64{Float64: 64.1, IsValid: true}
			err := json.Unmarshal([]byte(test.input), &f)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("json.Unmarshal() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("json.Unmarshal() expected error, got nil")
			}

			if f != test.expected {
				t.Errorf("json.Unmarshal() = %+v; want %+v", f, test.expected)
			}
		})
	}
}

func TestFloat64_MarshalJSONTo(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected string
	}{
		"Valid float64": {
			input:    nullable.Float64{Float64: 3.14, IsValid: true},
			expected: "3.14",
		},
		"Null value": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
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

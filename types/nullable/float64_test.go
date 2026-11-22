package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestFloat64_IsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected bool
	}{
		"Null": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
			expected: true,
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

			result := test.input.IsNull()
			if result != test.expected {
				t.Errorf("IsNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestFloat64_IsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Float64 {
				f := nullable.Float64{Float64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &f, "isExplicitNull", true)
				return f
			}(),
			expected: true,
		},
		"Implicit null": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
			expected: false,
		},
		"Valid value": {
			input:    nullable.Float64{Float64: 0, IsValid: true},
			expected: false,
		},
		"Valid value, but hacked isExplicitNull": {
			input: func() nullable.Float64 {
				f := nullable.Float64{Float64: 0, IsValid: true}
				structhelper.SetUnexportedField(t, &f, "isExplicitNull", true)
				return f
			}(),
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := test.input.IsExplicitNull()
			if result != test.expected {
				t.Errorf("IsExplicitNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestFloat64_ResetExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Float64 {
				f := nullable.Float64{Float64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &f, "isExplicitNull", true)
				return f
			}(),
			expected: false,
		},
		"Implicit null": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			test.input.ResetExplicitNull()
			result := test.input.IsExplicitNull()
			if result != test.expected {
				t.Errorf("IsExplicitNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestNewFloat64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    float64
		expected nullable.Float64
	}{
		"Valid float64": {
			input:    3.14,
			expected: nullable.Float64{Float64: 3.14, IsValid: true},
		},
		"Zero float64 (null)": {
			input:    0,
			expected: nullable.Float64{Float64: 0, IsValid: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			f := nullable.NewFloat64(test.input)
			if f != test.expected {
				t.Errorf("NewFloat64() = %+v; want %+v", f, test.expected)
			}
		})
	}
}

func TestNewValidFloat64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    float64
		expected nullable.Float64
	}{
		"Valid float64": {
			input:    3.14,
			expected: nullable.Float64{Float64: 3.14, IsValid: true},
		},
		"Zero float64": {
			input:    0,
			expected: nullable.Float64{Float64: 0, IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			f := nullable.NewValidFloat64(test.input)
			if f != test.expected {
				t.Errorf("NewValidFloat64() = %+v; want %+v", f, test.expected)
			}
		})
	}
}

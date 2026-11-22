package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestBool_IsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected bool
	}{
		"Null": {
			input:    nullable.Bool{Bool: false, IsValid: false},
			expected: true,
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

			result := test.input.IsNull()
			if result != test.expected {
				t.Errorf("IsNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestBool_IsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Bool {
				b := nullable.Bool{Bool: false, IsValid: false}
				structhelper.SetUnexportedField(t, &b, "isExplicitNull", true)
				return b
			}(),
			expected: true,
		},
		"Implicit null": {
			input:    nullable.Bool{Bool: false, IsValid: false},
			expected: false,
		},
		"Valid value": {
			input:    nullable.Bool{Bool: true, IsValid: true},
			expected: false,
		},
		"Valid value, but hacked isExplicitNull": {
			input: func() nullable.Bool {
				b := nullable.Bool{Bool: true, IsValid: true}
				structhelper.SetUnexportedField(t, &b, "isExplicitNull", true)
				return b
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

func TestBool_ResetExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Bool {
				b := nullable.Bool{Bool: false, IsValid: false}
				structhelper.SetUnexportedField(t, &b, "isExplicitNull", true)
				return b
			}(),
			expected: false,
		},
		"Implicit null": {
			input:    nullable.Bool{Bool: false, IsValid: false},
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

func TestNewBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    bool
		expected nullable.Bool
	}{
		"Valid bool true": {
			input:    true,
			expected: nullable.Bool{Bool: true, IsValid: true},
		},
		"Bool false (null)": {
			input:    false,
			expected: nullable.Bool{Bool: false, IsValid: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			b := nullable.NewBool(test.input)
			if b != test.expected {
				t.Errorf("NewBool() = %+v; want %+v", b, test.expected)
			}
		})
	}
}

func TestNewValidBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    bool
		expected nullable.Bool
	}{
		"Valid bool true": {
			input:    true,
			expected: nullable.Bool{Bool: true, IsValid: true},
		},
		"Valid bool false": {
			input:    false,
			expected: nullable.Bool{Bool: false, IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			b := nullable.NewValidBool(test.input)
			if b != test.expected {
				t.Errorf("NewValidBool() = %+v; want %+v", b, test.expected)
			}
		})
	}
}

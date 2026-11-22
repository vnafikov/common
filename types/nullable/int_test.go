package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestInt_IsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int
		expected bool
	}{
		"Null": {
			input:    nullable.Int{Int: 0, IsValid: false},
			expected: true,
		},
		"Valid value": {
			input:    nullable.Int{Int: 0, IsValid: true},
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

func TestInt_IsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Int {
				i := nullable.Int{Int: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
			}(),
			expected: true,
		},
		"Implicit null": {
			input:    nullable.Int{Int: 0, IsValid: false},
			expected: false,
		},
		"Valid value": {
			input:    nullable.Int{Int: 0, IsValid: true},
			expected: false,
		},
		"Valid value, but hacked isExplicitNull": {
			input: func() nullable.Int {
				i := nullable.Int{Int: 0, IsValid: true}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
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

func TestInt_ResetExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Int {
				i := nullable.Int{Int: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
			}(),
			expected: false,
		},
		"Implicit null": {
			input:    nullable.Int{Int: 0, IsValid: false},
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

func TestNewInt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    int
		expected nullable.Int
	}{
		"Valid int": {
			input:    15,
			expected: nullable.Int{Int: 15, IsValid: true},
		},
		"Zero int (null)": {
			input:    0,
			expected: nullable.Int{Int: 0, IsValid: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			i := nullable.NewInt(test.input)
			if i != test.expected {
				t.Errorf("NewInt() = %+v; want %+v", i, test.expected)
			}
		})
	}
}

func TestNewValidInt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    int
		expected nullable.Int
	}{
		"Valid int": {
			input:    15,
			expected: nullable.Int{Int: 15, IsValid: true},
		},
		"Zero int": {
			input:    0,
			expected: nullable.Int{Int: 0, IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			i := nullable.NewValidInt(test.input)
			if i != test.expected {
				t.Errorf("NewValidInt() = %+v; want %+v", i, test.expected)
			}
		})
	}
}

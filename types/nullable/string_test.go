package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestString_IsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.String
		expected bool
	}{
		"Null": {
			input:    nullable.String{String: "", IsValid: false},
			expected: true,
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

			result := test.input.IsNull()
			if result != test.expected {
				t.Errorf("IsNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestString_IsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.String
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.String {
				s := nullable.String{String: "", IsValid: false}
				structhelper.SetUnexportedField(t, &s, "isExplicitNull", true)
				return s
			}(),
			expected: true,
		},
		"Implicit null": {
			input:    nullable.String{String: "", IsValid: false},
			expected: false,
		},
		"Valid value": {
			input:    nullable.String{String: "", IsValid: true},
			expected: false,
		},
		"Valid value, but hacked isExplicitNull": {
			input: func() nullable.String {
				s := nullable.String{String: "", IsValid: true}
				structhelper.SetUnexportedField(t, &s, "isExplicitNull", true)
				return s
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

func TestString_ResetExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.String
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.String {
				s := nullable.String{String: "", IsValid: false}
				structhelper.SetUnexportedField(t, &s, "isExplicitNull", true)
				return s
			}(),
			expected: false,
		},
		"Implicit null": {
			input:    nullable.String{String: "", IsValid: false},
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

func TestNewString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected nullable.String
	}{
		"Valid string": {
			input:    "Lorem Ipsum",
			expected: nullable.String{String: "Lorem Ipsum", IsValid: true},
		},
		"Empty string (null)": {
			input:    "",
			expected: nullable.String{String: "", IsValid: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			s := nullable.NewString(test.input)
			if s != test.expected {
				t.Errorf("NewString() = %+v; want %+v", s, test.expected)
			}
		})
	}
}

func TestNewValidString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected nullable.String
	}{
		"Valid string": {
			input:    "Lorem Ipsum",
			expected: nullable.String{String: "Lorem Ipsum", IsValid: true},
		},
		"Empty string": {
			input:    "",
			expected: nullable.String{String: "", IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			s := nullable.NewValidString(test.input)
			if s != test.expected {
				t.Errorf("NewValidString() = %+v; want %+v", s, test.expected)
			}
		})
	}
}

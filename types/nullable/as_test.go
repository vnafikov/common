package nullable_test

import (
	"testing"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestAs_IsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.As[string]
		expected bool
	}{
		"Null": {
			input:    nullable.As[string]{V: "", IsValid: false},
			expected: true,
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

			result := test.input.IsNull()
			if result != test.expected {
				t.Errorf("IsNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestAs_IsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.As[string]
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.As[string] {
				as := nullable.As[string]{V: "", IsValid: false}
				structhelper.SetUnexportedField(t, &as, "isExplicitNull", true)
				return as
			}(),
			expected: true,
		},
		"Implicit null": {
			input:    nullable.As[string]{V: "", IsValid: false},
			expected: false,
		},
		"Valid value": {
			input:    nullable.As[string]{V: "", IsValid: true},
			expected: false,
		},
		"Valid value, but hacked isExplicitNull": {
			input: func() nullable.As[string] {
				as := nullable.As[string]{V: "", IsValid: true}
				structhelper.SetUnexportedField(t, &as, "isExplicitNull", true)
				return as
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

func TestAs_ResetExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.As[string]
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.As[string] {
				as := nullable.As[string]{V: "", IsValid: false}
				structhelper.SetUnexportedField(t, &as, "isExplicitNull", true)
				return as
			}(),
			expected: false,
		},
		"Implicit null": {
			input:    nullable.As[string]{V: "", IsValid: false},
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

func TestNewAs(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected nullable.As[string]
	}{
		"Valid string": {
			input:    "Lorem Ipsum",
			expected: nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
		},
		"Empty string (null)": {
			input:    "",
			expected: nullable.As[string]{V: "", IsValid: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			as := nullable.NewAs[string](test.input)
			if as != test.expected {
				t.Errorf("NewAs[string]() = %+v; want %+v", as, test.expected)
			}
		})
	}
}

func TestNewValidAs(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected nullable.As[string]
	}{
		"Valid string": {
			input:    "Lorem Ipsum",
			expected: nullable.As[string]{V: "Lorem Ipsum", IsValid: true},
		},
		"Empty string": {
			input:    "",
			expected: nullable.As[string]{V: "", IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			as := nullable.NewValidAs[string](test.input)
			if as != test.expected {
				t.Errorf("NewValidAs[string]() = %+v; want %+v", as, test.expected)
			}
		})
	}
}

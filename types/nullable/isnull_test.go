package nullable_test

import (
	"testing"
	"time"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

func TestIsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    any
		expected bool
	}{
		"Nil": {
			input:    nil,
			expected: true,
		},
		"Bool is null": {
			input:    nullable.Bool{Bool: false, IsValid: false},
			expected: true,
		},
		"Bool is valid": {
			input:    nullable.Bool{Bool: false, IsValid: true},
			expected: false,
		},
		"Float64 is null": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
			expected: true,
		},
		"Float64 is valid": {
			input:    nullable.Float64{Float64: 0, IsValid: true},
			expected: false,
		},
		"Int is null": {
			input:    nullable.Int{Int: 0, IsValid: false},
			expected: true,
		},
		"Int is valid": {
			input:    nullable.Int{Int: 0, IsValid: true},
			expected: false,
		},
		"Int64 is null": {
			input:    nullable.Int64{Int64: 0, IsValid: false},
			expected: true,
		},
		"Int64 is valid": {
			input:    nullable.Int64{Int64: 0, IsValid: true},
			expected: false,
		},
		"String is null": {
			input:    nullable.String{String: "", IsValid: false},
			expected: true,
		},
		"String is valid": {
			input:    nullable.String{String: "", IsValid: true},
			expected: false,
		},
		"Time is null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: true,
		},
		"Time is valid": {
			input:    nullable.Time{Time: time.Time{}, IsValid: true},
			expected: false,
		},
		"Chan is null": {
			input:    chan struct{}(nil),
			expected: true,
		},
		"Chan is valid": {
			input:    make(chan struct{}),
			expected: false,
		},
		"Func is null": {
			input:    (func())(nil),
			expected: true,
		},
		"Func is valid": {
			input:    func() {},
			expected: false,
		},
		"Interface is null": {
			input:    any((*int)(nil)),
			expected: true,
		},
		"Interface is valid": {
			input:    any(1),
			expected: false,
		},
		"Map is null": {
			input:    map[string]any(nil),
			expected: true,
		},
		"Map is valid": {
			input:    make(map[string]any),
			expected: false,
		},
		"Pointer is null": {
			input:    (*int)(nil),
			expected: true,
		},
		"Pointer is valid": {
			input:    new(int),
			expected: false,
		},
		"Slice is null": {
			input:    []byte(nil),
			expected: true,
		},
		"Slice is valid": {
			input:    []byte{},
			expected: false,
		},
		"String": {
			input:    "",
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := nullable.IsNull(test.input)
			if result != test.expected {
				t.Errorf("IsNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestIsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    any
		expected bool
	}{
		"Bool is explicit null": {
			input: func() nullable.Bool {
				b := nullable.Bool{Bool: false, IsValid: false}
				structhelper.SetUnexportedField(t, &b, "isExplicitNull", true)
				return b
			}(),
			expected: true,
		},
		"Bool is implicit null": {
			input:    nullable.Bool{Bool: false, IsValid: false},
			expected: false,
		},
		"Bool is valid": {
			input:    nullable.Bool{Bool: false, IsValid: true},
			expected: false,
		},
		"Float64 is explicit null": {
			input: func() nullable.Float64 {
				f := nullable.Float64{Float64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &f, "isExplicitNull", true)
				return f
			}(),
			expected: true,
		},
		"Float64 is implicit null": {
			input:    nullable.Float64{Float64: 0, IsValid: false},
			expected: false,
		},
		"Float64 is valid": {
			input:    nullable.Float64{Float64: 0, IsValid: true},
			expected: false,
		},
		"Int is explicit null": {
			input: func() nullable.Int {
				i := nullable.Int{Int: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
			}(),
			expected: true,
		},
		"Int is implicit null": {
			input:    nullable.Int{Int: 0, IsValid: false},
			expected: false,
		},
		"Int is valid": {
			input:    nullable.Int{Int: 0, IsValid: true},
			expected: false,
		},
		"Int64 is explicit null": {
			input: func() nullable.Int64 {
				i := nullable.Int64{Int64: 0, IsValid: false}
				structhelper.SetUnexportedField(t, &i, "isExplicitNull", true)
				return i
			}(),
			expected: true,
		},
		"Int64 is implicit null": {
			input:    nullable.Int64{Int64: 0, IsValid: false},
			expected: false,
		},
		"Int64 is valid": {
			input:    nullable.Int64{Int64: 0, IsValid: true},
			expected: false,
		},
		"String is explicit null": {
			input: func() nullable.String {
				s := nullable.String{String: "", IsValid: false}
				structhelper.SetUnexportedField(t, &s, "isExplicitNull", true)
				return s
			}(),
			expected: true,
		},
		"String is implicit null": {
			input:    nullable.String{String: "", IsValid: false},
			expected: false,
		},
		"String is valid": {
			input:    nullable.String{String: "", IsValid: true},
			expected: false,
		},
		"Time is explicit null": {
			input: func() nullable.Time {
				nt := nullable.Time{Time: time.Time{}, IsValid: false}
				structhelper.SetUnexportedField(t, &nt, "isExplicitNull", true)
				return nt
			}(),
			expected: true,
		},
		"Time is implicit null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: false,
		},
		"Time is valid": {
			input:    nullable.Time{Time: time.Time{}, IsValid: true},
			expected: false,
		},
		"String": {
			input:    "",
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := nullable.IsExplicitNull(test.input)
			if result != test.expected {
				t.Errorf("IsExplicitNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

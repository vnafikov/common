package validation_test

import (
	"reflect"
	"testing"

	"github.com/vnafikov/common/validation"
)

func TestValidator_AddError(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		init     func(*validation.Validator)
		expected []validation.Error
	}{
		"Has one error": {
			init:     func(v *validation.Validator) { v.AddError("name", validation.CodeMaxLen, 20) },
			expected: []validation.Error{{Namespace: "name", Code: validation.CodeMaxLen, Payload: 20}},
		},
		"Has two errors": {
			init: func(v *validation.Validator) {
				v.AddError("name", validation.CodeMaxLen, 20)
				v.AddError("email", validation.CodeFormat, nil)
			},
			expected: []validation.Error{
				{Namespace: "name", Code: validation.CodeMaxLen, Payload: 20},
				{Namespace: "email", Code: validation.CodeFormat, Payload: nil},
			},
		},
		"Has three errors": {
			init: func(v *validation.Validator) {
				v.AddError("name", validation.CodeMaxLen, 20)
				v.AddError("email", validation.CodeFormat, nil)
				v.AddError("age", validation.CodeMin, 18)
			},
			expected: []validation.Error{
				{Namespace: "name", Code: validation.CodeMaxLen, Payload: 20},
				{Namespace: "email", Code: validation.CodeFormat, Payload: nil},
				{Namespace: "age", Code: validation.CodeMin, Payload: 18},
			},
		},
		"No errors": {
			init:     func(_ *validation.Validator) {},
			expected: nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			var v validation.Validator
			test.init(&v)
			result := v.Errors
			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf("Errors = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestValidator_HasErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		init     func(*validation.Validator)
		expected bool
	}{
		"Has errors": {
			init:     func(v *validation.Validator) { v.AddError("email", validation.CodeFormat, nil) },
			expected: true,
		},
		"No errors": {
			init:     func(_ *validation.Validator) {},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			var v validation.Validator
			test.init(&v)
			result := v.HasErrors()
			if result != test.expected {
				t.Errorf("HasErrors() = %t; want %t", result, test.expected)
			}
		})
	}
}

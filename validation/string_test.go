package validation_test

import (
	"testing"

	"github.com/vnafikov/common/validation"
)

func TestHasNoNUL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected bool
	}{
		{input: "", expected: true},
		{input: "Привет 0", expected: true},
		{input: "\xff", expected: true},
		{input: "\x00Привет", expected: false},
		{input: "При\x00вет", expected: false},
		{input: "Привет\x00", expected: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := validation.HasNoNUL(test.input)
			if result != test.expected {
				t.Errorf("HasNoNUL(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

func TestIsUTF8WithoutNUL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected bool
	}{
		{input: "", expected: true},
		{input: "Привет", expected: true},
		{input: "\uFFFD", expected: true},
		{input: "a\x00b", expected: false},
		{input: "\xff", expected: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := validation.IsUTF8WithoutNUL(test.input)
			if result != test.expected {
				t.Errorf("IsUTF8WithoutNUL(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

func TestIsValidNonEmptyString(t *testing.T) {
	t.Parallel()

	const maxLen = 3
	tests := []struct {
		input    string
		expected bool
	}{
		{input: "", expected: false},
		{input: "a", expected: true},
		{input: "abc", expected: true},
		{input: "abcd", expected: false},
		{input: "я!", expected: true},
		{input: "яё🙂", expected: true},
		{input: "яё🙂!", expected: false},
		{input: "a\x00b", expected: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := validation.IsValidNonEmptyString(test.input, maxLen)
			if result != test.expected {
				t.Errorf("IsValidNonEmptyString(%q, %d) = %t; want %t", test.input, maxLen, result, test.expected)
			}
		})
	}
}

package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestIsBasicLatinUpper(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    rune
		expected bool
	}{
		{input: 'A', expected: true},
		{input: 'V', expected: true},
		{input: 'Z', expected: true},
		{input: 'a', expected: false},
		{input: 'v', expected: false},
		{input: 'z', expected: false},
		{input: '0', expected: false},
		{input: '7', expected: false},
		{input: '9', expected: false},
		{input: '&', expected: false},
		{input: '_', expected: false},
		{input: ' ', expected: false},
	}

	for _, test := range tests {
		t.Run(string(test.input), func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.IsBasicLatinUpper(test.input)
			if result != test.expected {
				t.Errorf("IsBasicLatinUpper(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

func TestIsBasicLatinLower(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    rune
		expected bool
	}{
		{input: 'A', expected: false},
		{input: 'V', expected: false},
		{input: 'Z', expected: false},
		{input: 'a', expected: true},
		{input: 'v', expected: true},
		{input: 'z', expected: true},
		{input: '0', expected: false},
		{input: '7', expected: false},
		{input: '9', expected: false},
		{input: '&', expected: false},
		{input: '_', expected: false},
		{input: ' ', expected: false},
	}

	for _, test := range tests {
		t.Run(string(test.input), func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.IsBasicLatinLower(test.input)
			if result != test.expected {
				t.Errorf("IsBasicLatinLower(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

func TestIsBasicLatinDigit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    rune
		expected bool
	}{
		{input: 'A', expected: false},
		{input: 'V', expected: false},
		{input: 'Z', expected: false},
		{input: 'a', expected: false},
		{input: 'v', expected: false},
		{input: 'z', expected: false},
		{input: '0', expected: true},
		{input: '7', expected: true},
		{input: '9', expected: true},
		{input: '&', expected: false},
		{input: '_', expected: false},
		{input: ' ', expected: false},
	}

	for _, test := range tests {
		t.Run(string(test.input), func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.IsBasicLatinDigit(test.input)
			if result != test.expected {
				t.Errorf("IsBasicLatinDigit(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

func TestIsBasicLatinUpperOrLowerOrDigit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    rune
		expected bool
	}{
		{input: 'A', expected: true},
		{input: 'V', expected: true},
		{input: 'Z', expected: true},
		{input: 'a', expected: true},
		{input: 'v', expected: true},
		{input: 'z', expected: true},
		{input: '0', expected: true},
		{input: '7', expected: true},
		{input: '9', expected: true},
		{input: '&', expected: false},
		{input: '_', expected: false},
		{input: ' ', expected: false},
	}

	for _, test := range tests {
		t.Run(string(test.input), func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.IsBasicLatinUpperOrLowerOrDigit(test.input)
			if result != test.expected {
				t.Errorf("IsBasicLatinUpperOrLowerOrDigit(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

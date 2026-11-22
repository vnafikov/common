package validation_test

import (
	"strings"
	"testing"

	"github.com/vnafikov/common/validation"
)

func TestIsValidHexToken(t *testing.T) {
	t.Parallel()

	const tokenLen = 64
	validToken := strings.Repeat("0123456789abcdef", 4)
	tests := []struct {
		input    string
		expected bool
	}{
		{input: validToken, expected: true},
		{input: "", expected: false},
		{input: validToken[:tokenLen-1], expected: false},
		{input: validToken + "0", expected: false},
		{input: strings.ToUpper(validToken), expected: false},
		{input: validToken[:tokenLen-1] + "g", expected: false},
		{input: validToken[:tokenLen-1] + "\x00", expected: false},
		{input: validToken[:tokenLen-1] + "\xff", expected: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := validation.IsValidHexToken(test.input, tokenLen)
			if result != test.expected {
				t.Errorf("IsValidHexToken(%q, %d) = %t; want %t", test.input, tokenLen, result, test.expected)
			}
		})
	}
}

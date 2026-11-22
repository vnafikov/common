package validation_test

import (
	"testing"

	"github.com/vnafikov/common/validation"
)

func TestIsValidIPOrPrefix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected bool
	}{
		{input: "192.0.2.1", expected: true},
		{input: "192.0.2.1/24", expected: true},
		{input: "2001:db8::1", expected: true},
		{input: "2001:db8::1/64", expected: true},
		{input: "", expected: false},
		{input: "example.com", expected: false},
		{input: "192.0.2.256", expected: false},
		{input: "192.0.2.1/33", expected: false},
		{input: "2001:db8::1/129", expected: false},
		{input: "fe80::1%eth0", expected: false},
		{input: "fe80::1%eth0/64", expected: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := validation.IsValidIPOrPrefix(test.input)
			if result != test.expected {
				t.Errorf("IsValidIPOrPrefix(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

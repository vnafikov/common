package validation_test

import (
	"testing"

	"github.com/vnafikov/common/validation"
)

func TestIsValidUUID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected bool
	}{
		{input: "550e8400-e29b-41d4-a716-446655440000", expected: true},
		{input: "550E8400-E29B-41D4-A716-446655440000", expected: true},
		{input: "", expected: false},
		{input: "550e8400e29b41d4a716446655440000", expected: false},
		{input: "550e8400-e29b-41d4-a716-44665544000g", expected: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := validation.IsValidUUID(test.input)
			if result != test.expected {
				t.Errorf("IsValidUUID(%q) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

package validation_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/vnafikov/common/validation"
)

func TestIsValidInt32(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    int64
		expected bool
	}{
		{input: math.MinInt32 - 1, expected: false},
		{input: math.MinInt32, expected: true},
		{input: 0, expected: true},
		{input: math.MaxInt32, expected: true},
		{input: math.MaxInt32 + 1, expected: false},
	}

	for _, test := range tests {
		if test.input < math.MinInt || test.input > math.MaxInt {
			continue
		}

		name := strconv.FormatInt(test.input, 10)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := validation.IsValidInt32(int(test.input))
			if result != test.expected {
				t.Errorf("IsValidInt32(%d) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

package num_test

import (
	"testing"

	"github.com/vnafikov/common/num"
)

func TestParseIntOrZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected int
	}{
		{input: "", expected: 0},
		{input: "text", expected: 0},
		{input: "text1", expected: 0},
		{input: " 9", expected: 0},
		{input: "64 1", expected: 0},
		{input: "64,1", expected: 0},
		{input: "64.1", expected: 0},
		{input: "18446744073709551615", expected: 0},
		{input: "2147483647", expected: 2147483647},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := num.ParseIntOrZero(test.input)
			if result != test.expected {
				t.Errorf("ParseIntOrZero(%q) = %d; want %d", test.input, result, test.expected)
			}
		})
	}
}

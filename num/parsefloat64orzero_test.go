package num_test

import (
	"testing"

	"github.com/vnafikov/common/num"
)

func TestParseFloat64OrZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected float64
	}{
		{input: "", expected: 0},
		{input: "text", expected: 0},
		{input: "text1", expected: 0},
		{input: " 9", expected: 0},
		{input: "64 1", expected: 0},
		{input: "64,1", expected: 0},
		{input: "64.1", expected: 64.1},
		{input: "128", expected: 128},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := num.ParseFloat64OrZero(test.input)
			if result != test.expected {
				t.Errorf("ParseFloat64OrZero(%q) = %f; want %f", test.input, result, test.expected)
			}
		})
	}
}

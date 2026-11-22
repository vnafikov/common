package num_test

import (
	"testing"

	"github.com/vnafikov/common/num"
)

func TestParseInt64OrZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected int64
	}{
		{input: "", expected: 0},
		{input: "text", expected: 0},
		{input: "text1", expected: 0},
		{input: " 9", expected: 0},
		{input: "64 1", expected: 0},
		{input: "64,1", expected: 0},
		{input: "64.1", expected: 0},
		{input: "18446744073709551615", expected: 0},
		{input: "9223372036854775807", expected: 9223372036854775807},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := num.ParseInt64OrZero(test.input)
			if result != test.expected {
				t.Errorf("ParseInt64OrZero(%q) = %d; want %d", test.input, result, test.expected)
			}
		})
	}
}

package num_test

import (
	"fmt"
	"testing"

	"github.com/vnafikov/common/constraints"
	"github.com/vnafikov/common/num"
)

type absTestCase[T constraints.SignedNumber] struct {
	input    T
	expected T
}

func TestAbs(t *testing.T) {
	t.Parallel()

	testsInt := []absTestCase[int]{
		{input: 0, expected: 0},
		{input: 1, expected: 1},
		{input: 27, expected: 27},
		{input: -1, expected: 1},
		{input: -27, expected: 27},
	}
	testsFloat64 := []absTestCase[float64]{
		{input: 0, expected: 0},
		{input: 1.1, expected: 1.1},
		{input: 27.7, expected: 27.7},
		{input: -1.7, expected: 1.7},
		{input: -27.11, expected: 27.11},
	}

	runAbsTests(t, testsInt)
	runAbsTests(t, testsFloat64)
}

func runAbsTests[T constraints.SignedNumber](t *testing.T, tests []absTestCase[T]) {
	t.Helper()

	for _, test := range tests {
		name := fmt.Sprintf("The absolute value of %v", test.input)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := num.Abs(test.input)
			if result != test.expected {
				t.Errorf("Abs(%v) = %v; want %v", test.input, result, test.expected)
			}
		})
	}
}

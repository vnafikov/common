package validation_test

import (
	"testing"

	"github.com/vnafikov/common/types/nullable"
	"github.com/vnafikov/common/validation"
)

func TestIsValidUTCOffset(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int
		expected bool
	}{
		"Null offset":      {input: nullable.Int{}, expected: true},
		"Below minimum":    {input: nullable.NewValidInt(-12*60*60 - 60), expected: false},
		"Minimum":          {input: nullable.NewValidInt(-12 * 60 * 60), expected: true},
		"UTC":              {input: nullable.NewValidInt(0), expected: true},
		"West of UTC":      {input: nullable.NewValidInt(-3*60*60 - 30*60), expected: true},
		"East of UTC":      {input: nullable.NewValidInt(5*60*60 + 45*60), expected: true},
		"Minus one second": {input: nullable.NewValidInt(-1), expected: false},
		"Plus one second":  {input: nullable.NewValidInt(1), expected: false},
		"Maximum":          {input: nullable.NewValidInt(14 * 60 * 60), expected: true},
		"Above maximum":    {input: nullable.NewValidInt(14*60*60 + 60), expected: false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := validation.IsValidUTCOffset(test.input)
			if result != test.expected {
				t.Errorf("IsValidUTCOffset(%+v) = %t; want %t", test.input, result, test.expected)
			}
		})
	}
}

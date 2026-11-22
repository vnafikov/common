package datetime_test

import (
	"testing"
	"time"

	"github.com/vnafikov/common/datetime"
)

func TestDaysInMonth(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputYear  int
		inputMonth time.Month
		expected   int
	}{
		"January":          {inputYear: 2023, inputMonth: time.January, expected: 31},
		"April":            {inputYear: 2023, inputMonth: time.April, expected: 30},
		"February":         {inputYear: 2023, inputMonth: time.February, expected: 28},
		"Leap February":    {inputYear: 2024, inputMonth: time.February, expected: 29},
		"Non-leap century": {inputYear: 1900, inputMonth: time.February, expected: 28},
		"Leap century":     {inputYear: 2000, inputMonth: time.February, expected: 29},
		"December":         {inputYear: 2023, inputMonth: time.December, expected: 31},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := datetime.DaysInMonth(test.inputYear, test.inputMonth)
			if result != test.expected {
				t.Errorf("DaysInMonth(%d, %d) = %d; want %d", test.inputYear, test.inputMonth, result, test.expected)
			}
		})
	}
}

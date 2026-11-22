package datetime_test

import (
	"testing"
	"time"

	"github.com/vnafikov/common/datetime"
)

const (
	rfc3339Timestamp      = "2006-01-02T15:04:05+07:00"
	rfc3339ZTimestamp     = "2006-01-02T15:04:05Z"
	rfc3339MilliTimestamp = "2006-01-02T15:04:05.9+07:00"
	rfc3339NanoTimestamp  = "2006-01-02T15:04:05.999999999+07:00"
)

var (
	parsedRFC3339, _      = time.Parse(time.RFC3339, rfc3339Timestamp)
	parsedRFC3339Z, _     = time.Parse(time.RFC3339, rfc3339ZTimestamp)
	parsedRFC3339Milli, _ = time.Parse(time.RFC3339, rfc3339MilliTimestamp)
	parsedRFC3339Nano, _  = time.Parse(time.RFC3339, rfc3339NanoTimestamp)
	parsedDateTime, _     = time.Parse(time.DateTime, time.DateTime)
	parsedDateOnly, _     = time.Parse(time.DateOnly, time.DateOnly)
	parsedTimeOnly, _     = time.Parse(time.TimeOnly, time.TimeOnly)
	parsedTime, _         = time.Parse(datetime.TimeLayout, datetime.TimeLayout)
)

func TestParse(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        time.Time
		isErrorExpected bool
	}{
		"DateTime": {
			input:           time.DateTime,
			expected:        parsedDateTime,
			isErrorExpected: false,
		},
		"DateOnly": {
			input:           time.DateOnly,
			expected:        parsedDateOnly,
			isErrorExpected: false,
		},
		"TimeOnly": {
			input:           time.TimeOnly,
			expected:        parsedTimeOnly,
			isErrorExpected: false,
		},
		"TimeLayout": {
			input:           datetime.TimeLayout,
			expected:        parsedTime,
			isErrorExpected: false,
		},
		"RFC3339": {
			input:           rfc3339Timestamp,
			expected:        parsedRFC3339,
			isErrorExpected: false,
		},
		"RFC3339Z": {
			input:           rfc3339ZTimestamp,
			expected:        parsedRFC3339Z,
			isErrorExpected: false,
		},
		"RFC3339Milli": {
			input:           rfc3339MilliTimestamp,
			expected:        parsedRFC3339Milli,
			isErrorExpected: false,
		},
		"RFC3339Nano": {
			input:           rfc3339NanoTimestamp,
			expected:        parsedRFC3339Nano,
			isErrorExpected: false,
		},
		"No matching layout for datetime without seconds": {
			input:           "2006-01-02 15:04",
			expected:        time.Time{},
			isErrorExpected: true,
		},
		"No matching layout for incomplete RFC3339": {
			input:           "2006-01-02T15:04:05",
			expected:        time.Time{},
			isErrorExpected: true,
		},
		"No matching layout for invalid RFC3339": {
			input:           time.RFC3339,
			expected:        time.Time{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result, err := datetime.Parse(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Parse(%q) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("Parse(%q) expected error, got nil", test.input)
			}

			if result != test.expected {
				t.Errorf("Parse(%q) = %+v; want %+v", test.input, result, test.expected)
			}
		})
	}
}

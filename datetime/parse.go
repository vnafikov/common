package datetime

import "time"

const (
	rfc3339Len    = len(time.RFC3339) - len("07:00")
	dateTimeLen   = len(time.DateTime)
	dateOnlyLen   = len(time.DateOnly)
	timeOnlyLen   = len(time.TimeOnly)
	timeLayoutLen = len(TimeLayout)
)

func Parse(value string) (time.Time, error) {
	l := len(value)
	var layout string
	switch l {
	case dateTimeLen:
		layout = time.DateTime
	case dateOnlyLen:
		layout = time.DateOnly
	case timeOnlyLen:
		layout = time.TimeOnly
	case timeLayoutLen:
		layout = TimeLayout
	default:
		if l < rfc3339Len {
			return time.Time{}, ErrNoMatchingLayout
		}

		layout = time.RFC3339
	}
	return time.Parse(layout, value)
}

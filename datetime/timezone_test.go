package datetime_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vnafikov/common/datetime"
	"github.com/vnafikov/common/types/nullable"
)

const (
	timestamp   = "2014-06-27T13:01:17+00:00"
	timestampTZ = "2014-06-27T18:01:17+05:00"

	envTZ = "TZ"
)

var (
	parsedTimestamp, _   = time.Parse(time.RFC3339, timestamp)
	parsedTimestampTZ, _ = time.Parse(time.RFC3339, timestampTZ)
)

func TestInTimeZone(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputTime   time.Time
		inputOffset nullable.Int
		expected    nullable.Time
	}{
		"The UTC offset is null": {
			inputTime:   parsedTimestamp,
			inputOffset: nullable.Int{},
			expected:    nullable.Time{},
		},
		"The UTC offset is 0, and the time is in UTC": {
			inputTime:   parsedTimestamp,
			inputOffset: nullable.NewValidInt(0),
			expected:    nullable.NewTime(parsedTimestamp.In(time.UTC)),
		},
		"The UTC offset is 0, and the time is in time zone": {
			inputTime:   parsedTimestampTZ,
			inputOffset: nullable.NewValidInt(0),
			expected:    nullable.NewTime(parsedTimestamp.In(time.UTC)),
		},
		"The UTC offset is 0, and the time is a zero value": {
			inputTime:   time.Time{},
			inputOffset: nullable.NewValidInt(0),
			expected:    nullable.Time{},
		},
		"The UTC offset corresponds to +5:00": {
			inputTime:   parsedTimestamp,
			inputOffset: nullable.NewInt(5 * 60 * 60),
			expected:    nullable.NewTime(parsedTimestampTZ),
		},
		"The UTC offset corresponds to +5:00, and the time is a zero value": {
			inputTime:   time.Time{},
			inputOffset: nullable.NewInt(5 * 60 * 60),
			expected:    nullable.NewTime(time.Time{}.In(time.FixedZone("", 5*60*60))),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := datetime.InTimeZone(test.inputTime, test.inputOffset)
			_, resultOffset := result.Time.Zone()
			_, expectedOffset := test.expected.Time.Zone()
			if result.IsValid != test.expected.IsValid ||
				!result.Time.Equal(test.expected.Time) ||
				resultOffset != expectedOffset {
				t.Errorf("InTimeZone() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestFormatTimeZoneOffset(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    int
		expected string
	}{
		{input: 0, expected: "+0:00"},
		{input: 3600, expected: "+1:00"},
		{input: 5400, expected: "+1:30"},
		{input: 36600, expected: "+10:10"},
		{input: -3600, expected: "-1:00"},
		{input: -5400, expected: "-1:30"},
		{input: -36600, expected: "-10:10"},
	}

	for _, test := range tests {
		name := fmt.Sprintf("%d seconds", test.input)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := datetime.FormatTimeZoneOffset(test.input)
			if result != test.expected {
				t.Errorf("FormatTimeZoneOffset(%d) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}

func TestSetTimeZoneEnv(t *testing.T) {
	tests := map[string]struct {
		init     func()
		expected string
	}{
		"No env TZ":       {init: func() { initUnsetTimeZoneEnv(t) }, expected: ""},
		"An empty env TZ": {init: func() { initSetTimeZoneEnv(t, "") }, expected: ""},
		"Env TZ is set":   {init: func() { initSetTimeZoneEnv(t, "Asia/Yekaterinburg") }, expected: "Asia/Yekaterinburg"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			if err := datetime.SetTimeZoneEnv(); err != nil {
				t.Fatalf("SetTimeZoneEnv() error = %q", err)
			}

			result, ok := os.LookupEnv(envTZ)
			if !ok {
				t.Fatalf("env %q is not set", envTZ)
			}

			if result != test.expected {
				t.Errorf("env %s = %q; want %q", envTZ, result, test.expected)
			}
		})
	}
}

func initUnsetTimeZoneEnv(t *testing.T) {
	t.Helper()

	if err := os.Unsetenv(envTZ); err != nil {
		t.Fatalf("os.Unsetenv(%q) error = %q", envTZ, err)
	}
}

func initSetTimeZoneEnv(t *testing.T, value string) {
	t.Helper()

	t.Setenv(envTZ, value)
}

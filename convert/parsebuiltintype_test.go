package convert_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/vnafikov/common/convert"
	"github.com/vnafikov/common/datetime"
)

var (
	parsedDateTime, _ = time.Parse(time.DateTime, time.DateTime)
	parsedTime, _     = time.Parse(datetime.TimeLayout, "15:16")
)

func TestParseBuiltinTypeFromStrings(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputValues   []string
		inputTypeName string
		expected      any
	}{
		"bool parsed values are ok": {
			inputValues:   []string{"", "true", "false", "ok", "7"},
			inputTypeName: "bool",
			expected:      []any{true, false},
		},
		"bool parsed values are not ok": {
			inputValues:   []string{"", "ok"},
			inputTypeName: "bool",
			expected:      []any(nil),
		},
		"bool parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "bool",
			expected:      []any(nil),
		},
		"int parsed values are ok": {
			inputValues:   []string{"", "7", "15", "true", "64.1"},
			inputTypeName: "int",
			expected:      []any{7, 15},
		},
		"int parsed values are not ok": {
			inputValues:   []string{"", "true", "64.1"},
			inputTypeName: "int",
			expected:      []any(nil),
		},
		"int parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "int",
			expected:      []any(nil),
		},
		"int64 parsed values are ok": {
			inputValues:   []string{"", "7", "15", "true", "64.1", "9223372036854775807"},
			inputTypeName: "int64",
			expected:      []any{int64(7), int64(15), int64(9223372036854775807)},
		},
		"int64 parsed values are not ok": {
			inputValues:   []string{"", "true", "64.1", "18446744073709551615"},
			inputTypeName: "int64",
			expected:      []any(nil),
		},
		"int64 parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "int64",
			expected:      []any(nil),
		},
		"float64 parsed values are ok": {
			inputValues:   []string{"", "7", "15", "true", "64.1", "128.33", "256.1.1"},
			inputTypeName: "float64",
			expected:      []any{7.0, 15.0, 64.1, 128.33},
		},
		"float64 parsed values are not ok": {
			inputValues:   []string{"", "true", "256.1.1"},
			inputTypeName: "float64",
			expected:      []any(nil),
		},
		"float64 parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "float64",
			expected:      []any(nil),
		},
		"string parsed values are ok": {
			inputValues:   []string{"", "7", "true", "the text"},
			inputTypeName: "string",
			expected:      []any{"", "7", "true", "the text"},
		},
		"string parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "string",
			expected:      []any(nil),
		},
		"time.Time parsed values are ok": {
			inputValues:   []string{"", "7", "true", time.DateTime, "15:16", "99:99"},
			inputTypeName: "time.Time",
			expected:      []any{parsedDateTime, parsedTime},
		},
		"time.Time parsed values are not ok": {
			inputValues:   []string{"", "7", "true", time.RFC3339, "15:16:", "99:99"},
			inputTypeName: "time.Time",
			expected:      []any(nil),
		},
		"time.Time parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "time.Time",
			expected:      []any(nil),
		},
		"nullable.Bool parsed values are ok": {
			inputValues:   []string{"", "true", "false", "ok", "7"},
			inputTypeName: "nullable.Bool",
			expected:      []any{nil, true, false},
		},
		"nullable.Bool parsed values are not ok": {
			inputValues:   []string{"ok"},
			inputTypeName: "nullable.Bool",
			expected:      []any(nil),
		},
		"nullable.Bool parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "nullable.Bool",
			expected:      []any(nil),
		},
		"nullable.Int parsed values are ok": {
			inputValues:   []string{"", "7", "15", "true", "64.1"},
			inputTypeName: "nullable.Int",
			expected:      []any{nil, 7, 15},
		},
		"nullable.Int parsed values are not ok": {
			inputValues:   []string{"true", "64.1"},
			inputTypeName: "nullable.Int",
			expected:      []any(nil),
		},
		"nullable.Int parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "nullable.Int",
			expected:      []any(nil),
		},
		"nullable.Int64 parsed values are ok": {
			inputValues:   []string{"", "7", "15", "true", "64.1", "9223372036854775807"},
			inputTypeName: "nullable.Int64",
			expected:      []any{nil, int64(7), int64(15), int64(9223372036854775807)},
		},
		"nullable.Int64 parsed values are not ok": {
			inputValues:   []string{"true", "64.1", "18446744073709551615"},
			inputTypeName: "nullable.Int64",
			expected:      []any(nil),
		},
		"nullable.Int64 parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "nullable.Int64",
			expected:      []any(nil),
		},
		"nullable.Float64 parsed values are ok": {
			inputValues:   []string{"", "7", "15", "true", "64.1", "128.33", "256.1.1"},
			inputTypeName: "nullable.Float64",
			expected:      []any{nil, 7.0, 15.0, 64.1, 128.33},
		},
		"nullable.Float64 parsed values are not ok": {
			inputValues:   []string{"true", "256.1.1"},
			inputTypeName: "nullable.Float64",
			expected:      []any(nil),
		},
		"nullable.Float64 parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "nullable.Float64",
			expected:      []any(nil),
		},
		"nullable.String parsed values are ok": {
			inputValues:   []string{"", "7", "true", "the text"},
			inputTypeName: "nullable.String",
			expected:      []any{nil, "7", "true", "the text"},
		},
		"nullable.String parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "nullable.String",
			expected:      []any(nil),
		},
		"nullable.Time parsed values are ok": {
			inputValues:   []string{"", "7", "true", time.DateTime, "15:16", "99:99"},
			inputTypeName: "nullable.Time",
			expected:      []any{nil, parsedDateTime, parsedTime},
		},
		"nullable.Time parsed values are not ok": {
			inputValues:   []string{"7", "true", time.RFC3339, "15:16:", "99:99"},
			inputTypeName: "nullable.Time",
			expected:      []any(nil),
		},
		"nullable.Time parsed values are empty": {
			inputValues:   []string{},
			inputTypeName: "nullable.Time",
			expected:      []any(nil),
		},
		"Parsed values of unknown type are not ok": {
			inputValues:   []string{"", "r", "true"},
			inputTypeName: "rune",
			expected:      []any(nil),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := convert.ParseBuiltinTypeFromStrings(test.inputValues, test.inputTypeName)
			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf("ParseBuiltinTypeFromStrings() = %s; want %s", result, test.expected)
			}
		})
	}
}

package nullable_test

import (
	"testing"
	"time"

	"github.com/vnafikov/common/test/helpers/structhelper"
	"github.com/vnafikov/common/types/nullable"
)

const timestamp = "2014-06-27T13:01:17Z"

var parsedTimestamp, _ = time.Parse(time.RFC3339, timestamp)

func TestTime_IsNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected bool
	}{
		"Null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: true,
		},
		"Valid value": {
			input:    nullable.Time{Time: time.Time{}, IsValid: true},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := test.input.IsNull()
			if result != test.expected {
				t.Errorf("IsNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestTime_IsExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Time {
				nt := nullable.Time{Time: time.Time{}, IsValid: false}
				structhelper.SetUnexportedField(t, &nt, "isExplicitNull", true)
				return nt
			}(),
			expected: true,
		},
		"Implicit null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: false,
		},
		"Valid value": {
			input:    nullable.Time{Time: time.Time{}, IsValid: true},
			expected: false,
		},
		"Valid value, but hacked isExplicitNull": {
			input: func() nullable.Time {
				nt := nullable.Time{Time: time.Time{}, IsValid: true}
				structhelper.SetUnexportedField(t, &nt, "isExplicitNull", true)
				return nt
			}(),
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := test.input.IsExplicitNull()
			if result != test.expected {
				t.Errorf("IsExplicitNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestTime_ResetExplicitNull(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected bool
	}{
		"Explicit null": {
			input: func() nullable.Time {
				nt := nullable.Time{Time: time.Time{}, IsValid: false}
				structhelper.SetUnexportedField(t, &nt, "isExplicitNull", true)
				return nt
			}(),
			expected: false,
		},
		"Implicit null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			test.input.ResetExplicitNull()
			result := test.input.IsExplicitNull()
			if result != test.expected {
				t.Errorf("IsExplicitNull() = %t; want %t", result, test.expected)
			}
		})
	}
}

func TestTime_DateString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected nullable.String
	}{
		"Null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: nullable.String{String: "", IsValid: false},
		},
		"Valid value": {
			input:    nullable.Time{Time: parsedTimestamp, IsValid: true},
			expected: nullable.String{String: "27.06.2014", IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := test.input.DateString()
			if result != test.expected {
				t.Errorf("DateString() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestTime_TimeString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Time
		expected nullable.String
	}{
		"Null": {
			input:    nullable.Time{Time: time.Time{}, IsValid: false},
			expected: nullable.String{String: "", IsValid: false},
		},
		"Valid value": {
			input:    nullable.Time{Time: parsedTimestamp, IsValid: true},
			expected: nullable.String{String: "13:01", IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := test.input.TimeString()
			if result != test.expected {
				t.Errorf("TimeString() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestNewTime(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    time.Time
		expected nullable.Time
	}{
		"Valid time": {
			input:    parsedTimestamp,
			expected: nullable.Time{Time: parsedTimestamp, IsValid: true},
		},
		"Zero time (null)": {
			input:    time.Time{},
			expected: nullable.Time{Time: time.Time{}, IsValid: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			nt := nullable.NewTime(test.input)
			if nt != test.expected {
				t.Errorf("NewTime() = %+v; want %+v", nt, test.expected)
			}
		})
	}
}

func TestNewValidTime(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    time.Time
		expected nullable.Time
	}{
		"Valid time": {
			input:    parsedTimestamp,
			expected: nullable.Time{Time: parsedTimestamp, IsValid: true},
		},
		"Zero time": {
			input:    time.Time{},
			expected: nullable.Time{Time: time.Time{}, IsValid: true},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			nt := nullable.NewValidTime(test.input)
			if nt != test.expected {
				t.Errorf("NewValidTime() = %+v; want %+v", nt, test.expected)
			}
		})
	}
}

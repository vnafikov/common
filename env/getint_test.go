package env_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/vnafikov/common/env"
)

func TestGetInt(t *testing.T) {
	tests := []struct {
		init              func()
		inputKey          string
		inputDefaultValue int
		expected          int
		expectedError     error
	}{
		{
			init:              func() {},
			inputKey:          "NoEnv",
			inputDefaultValue: 0,
			expected:          0,
			expectedError:     nil,
		},
		{
			init:              func() {},
			inputKey:          "NoEnv",
			inputDefaultValue: 10,
			expected:          10,
			expectedError:     nil,
		},
		{
			init:              func() { initIntEnv(t, 1, "") },
			inputKey:          "IntEnv1-",
			inputDefaultValue: 10,
			expected:          10,
			expectedError:     nil,
		},
		{
			init:              func() { initIntEnv(t, 2, "0") },
			inputKey:          "IntEnv2-0",
			inputDefaultValue: 10,
			expected:          0,
			expectedError:     nil,
		},
		{
			init:              func() { initIntEnv(t, 3, "42") },
			inputKey:          "IntEnv3-42",
			inputDefaultValue: 0,
			expected:          42,
			expectedError:     nil,
		},
		{
			init:              func() { initIntEnv(t, 4, "-42") },
			inputKey:          "IntEnv4--42",
			inputDefaultValue: 0,
			expected:          -42,
			expectedError:     nil,
		},
		{
			init:              func() { initIntEnv(t, 5, "text") },
			inputKey:          "IntEnv5-text",
			inputDefaultValue: 10,
			expected:          0,
			expectedError:     strconv.ErrSyntax,
		},
	}

	for _, test := range tests {
		name := fmt.Sprintf("GetInt(%q, %d)", test.inputKey, test.inputDefaultValue)
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			result, err := env.GetInt(test.inputKey, test.inputDefaultValue)
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("GetInt(%q, %d) error = %q; want %q", test.inputKey, test.inputDefaultValue, err, test.expectedError)
			}

			if result != test.expected {
				t.Errorf("GetInt(%q, %d) = %d; want %d", test.inputKey, test.inputDefaultValue, result, test.expected)
			}
		})
	}
}

func TestGetIntStrict(t *testing.T) {
	tests := []struct {
		init          func()
		inputKey      string
		expected      int
		expectedError error
	}{
		{init: func() {}, inputKey: "NoEnv", expected: 0, expectedError: env.ErrEmptyValue},
		{init: func() { initIntEnv(t, 6, "") }, inputKey: "IntEnv6-", expected: 0, expectedError: env.ErrEmptyValue},
		{init: func() { initIntEnv(t, 7, "0") }, inputKey: "IntEnv7-0", expected: 0, expectedError: nil},
		{init: func() { initIntEnv(t, 8, "42") }, inputKey: "IntEnv8-42", expected: 42, expectedError: nil},
		{init: func() { initIntEnv(t, 9, "-42") }, inputKey: "IntEnv9--42", expected: -42, expectedError: nil},
		{init: func() { initIntEnv(t, 10, "text") }, inputKey: "IntEnv10-text", expected: 0, expectedError: strconv.ErrSyntax},
	}

	for _, test := range tests {
		name := fmt.Sprintf("GetIntStrict(%q)", test.inputKey)
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			result, err := env.GetIntStrict(test.inputKey)
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("GetIntStrict(%q) error = %q; want %q", test.inputKey, err, test.expectedError)
			}

			if result != test.expected {
				t.Errorf("GetIntStrict(%q) = %d; want %d", test.inputKey, result, test.expected)
			}
		})
	}
}

func initIntEnv(t *testing.T, num int, value string) {
	t.Helper()

	t.Setenv("IntEnv"+strconv.Itoa(num)+"-"+value, value)
}

package env_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/vnafikov/common/env"
)

func TestGetString(t *testing.T) {
	tests := []struct {
		init              func()
		inputKey          string
		inputDefaultValue string
		expected          string
	}{
		{init: func() {}, inputKey: "NoEnv", inputDefaultValue: "", expected: ""},
		{init: func() {}, inputKey: "NoEnv", inputDefaultValue: "DefaultValue", expected: "DefaultValue"},
		{init: func() { initStringEnv(t, "") }, inputKey: "StringEnv-", inputDefaultValue: "DefaultValue", expected: "DefaultValue"},
		{init: func() { initStringEnv(t, "false") }, inputKey: "StringEnv-false", inputDefaultValue: "", expected: "false"},
		{init: func() { initStringEnv(t, "text") }, inputKey: "StringEnv-text", inputDefaultValue: "", expected: "text"},
		{init: func() { initStringEnv(t, "cont") }, inputKey: "StringEnv-cont", inputDefaultValue: "DefaultValue", expected: "cont"},
	}

	for _, test := range tests {
		name := fmt.Sprintf("GetString(%q, %q)", test.inputKey, test.inputDefaultValue)
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			result := env.GetString(test.inputKey, test.inputDefaultValue)
			if result != test.expected {
				t.Errorf("GetString(%q, %q) = %q; want %q", test.inputKey, test.inputDefaultValue, result, test.expected)
			}
		})
	}
}

func TestGetStringStrict(t *testing.T) {
	tests := []struct {
		init          func()
		inputKey      string
		expected      string
		expectedError error
	}{
		{init: func() {}, inputKey: "NoEnv", expected: "", expectedError: env.ErrEmptyValue},
		{init: func() { initStringEnv(t, "") }, inputKey: "StringEnv-", expected: "", expectedError: env.ErrEmptyValue},
		{init: func() { initStringEnv(t, "false") }, inputKey: "StringEnv-false", expected: "false", expectedError: nil},
		{init: func() { initStringEnv(t, "text") }, inputKey: "StringEnv-text", expected: "text", expectedError: nil},
	}

	for _, test := range tests {
		name := fmt.Sprintf("GetStringStrict(%q)", test.inputKey)
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			result, err := env.GetStringStrict(test.inputKey)
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("GetStringStrict(%q) error = %q; want %q", test.inputKey, err, test.expectedError)
			}

			if result != test.expected {
				t.Errorf("GetStringStrict(%q) = %q; want %q", test.inputKey, result, test.expected)
			}
		})
	}
}

func initStringEnv(t *testing.T, value string) {
	t.Helper()

	t.Setenv("StringEnv-"+value, value)
}

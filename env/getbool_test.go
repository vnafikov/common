package env_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/vnafikov/common/env"
)

func TestGetBool(t *testing.T) {
	tests := []struct {
		init              func()
		inputKey          string
		inputDefaultValue bool
		expected          bool
	}{
		{init: func() {}, inputKey: "NoEnv", inputDefaultValue: true, expected: true},
		{init: func() {}, inputKey: "NoEnv", inputDefaultValue: false, expected: false},
		{init: func() { initBoolEnv(t, 1, "") }, inputKey: "BoolEnv1-", inputDefaultValue: true, expected: true},
		{init: func() { initBoolEnv(t, 2, "") }, inputKey: "BoolEnv2-", inputDefaultValue: false, expected: false},
		{init: func() { initBoolEnv(t, 3, "text") }, inputKey: "BoolEnv3-text", inputDefaultValue: false, expected: true},
		{init: func() { initBoolEnv(t, 4, "0") }, inputKey: "BoolEnv4-0", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 5, "f") }, inputKey: "BoolEnv5-f", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 6, "F") }, inputKey: "BoolEnv6-F", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 7, "false") }, inputKey: "BoolEnv7-false", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 8, "False") }, inputKey: "BoolEnv8-False", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 9, "FALSE") }, inputKey: "BoolEnv9-FALSE", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 10, "FAlse") }, inputKey: "BoolEnv10-FAlse", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 11, "fAlSE") }, inputKey: "BoolEnv11-fAlSE", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 12, "off") }, inputKey: "BoolEnv12-off", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 13, "Off") }, inputKey: "BoolEnv13-Off", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 14, "OFF") }, inputKey: "BoolEnv14-OFF", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 15, "n") }, inputKey: "BoolEnv15-n", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 16, "N") }, inputKey: "BoolEnv16-N", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 17, "no") }, inputKey: "BoolEnv17-no", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 18, "No") }, inputKey: "BoolEnv18-No", inputDefaultValue: true, expected: false},
		{init: func() { initBoolEnv(t, 19, "NO") }, inputKey: "BoolEnv19-NO", inputDefaultValue: true, expected: false},
	}

	for _, test := range tests {
		name := fmt.Sprintf("GetBool(%q, %t)", test.inputKey, test.inputDefaultValue)
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			result := env.GetBool(test.inputKey, test.inputDefaultValue)
			if result != test.expected {
				t.Errorf("GetBool(%q, %t) = %t; want %t", test.inputKey, test.inputDefaultValue, result, test.expected)
			}
		})
	}
}

func TestGetBoolStrict(t *testing.T) {
	tests := []struct {
		init          func()
		inputKey      string
		expected      bool
		expectedError error
	}{
		{init: func() {}, inputKey: "NoEnv", expected: false, expectedError: env.ErrEmptyValue},
		{init: func() { initBoolEnv(t, 20, "") }, inputKey: "BoolEnv20-", expected: false, expectedError: env.ErrEmptyValue},
		{init: func() { initBoolEnv(t, 21, "text") }, inputKey: "BoolEnv21-text", expected: true, expectedError: nil},
		{init: func() { initBoolEnv(t, 22, "true") }, inputKey: "BoolEnv22-true", expected: true, expectedError: nil},
		{init: func() { initBoolEnv(t, 23, "false") }, inputKey: "BoolEnv23-false", expected: false, expectedError: nil},
	}

	for _, test := range tests {
		name := fmt.Sprintf("GetBoolStrict(%q)", test.inputKey)
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			test.init()
			result, err := env.GetBoolStrict(test.inputKey)
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("GetBoolStrict(%q) error = %q; want %q", test.inputKey, err, test.expectedError)
			}

			if result != test.expected {
				t.Errorf("GetBoolStrict(%q) = %t; want %t", test.inputKey, result, test.expected)
			}
		})
	}
}

func initBoolEnv(t *testing.T, num int, value string) {
	t.Helper()

	t.Setenv("BoolEnv"+strconv.Itoa(num)+"-"+value, value)
}

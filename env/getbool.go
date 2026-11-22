package env

import (
	"os"
	"strings"
)

func GetBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return toBool(value)
}

func toBool(value string) bool {
	lowerValue := strings.ToLower(value)
	switch lowerValue {
	case "0", "f", "false", "off", "n", "no":
		return false
	}
	return true
}

func GetBoolStrict(key string) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return false, ErrEmptyValue
	}
	return toBool(value), nil
}

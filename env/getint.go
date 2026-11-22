package env

import (
	"os"
	"strconv"
)

func GetInt(key string, defaultValue int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(value)
}

func GetIntStrict(key string) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return 0, ErrEmptyValue
	}
	return strconv.Atoi(value)
}

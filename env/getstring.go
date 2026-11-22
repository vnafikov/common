package env

import "os"

func GetString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func GetStringStrict(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", ErrEmptyValue
	}
	return value, nil
}

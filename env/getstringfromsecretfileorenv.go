package env

// GetStringFromSecretFileOrEnv возвращает текстовое содержимое файла (Docker secret) или переменной окружения.
func GetStringFromSecretFileOrEnv(key, defaultValue string) (string, error) {
	value, err := getSecretFileEnvAndRead(key)
	if err != nil {
		return "", err
	}
	if value != nil {
		return string(value), nil
	}
	return GetString(key, defaultValue), nil
}

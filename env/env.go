package env

import (
	"fmt"
	"os"

	"github.com/vnafikov/common/filesystem"
)

// var вместо const, чтобы переопределять в тестах.
var secretsPath = "/run/secrets/"

/*
getSecretFileEnvAndRead читает переменную окружения (содержит относительный путь к Docker secret) и содержимое файла.

key - имя переменной окружения без суффикса "_FILE".
*/
func getSecretFileEnvAndRead(key string) ([]byte, error) {
	path := getSecretFileEnv(key)
	if path == "" {
		return nil, nil
	}
	return readFile(secretsPath, path)
}

/*
getSecretFileEnv читает переменную окружения (содержит относительный путь к Docker secret).

key - имя переменной окружения без суффикса "_FILE".
*/
func getSecretFileEnv(key string) (path string) {
	return os.Getenv(key + "_FILE")
}

func readFile(rootPath, path string) ([]byte, error) {
	var data []byte
	err := filesystem.WithRoot(rootPath, func(root *os.Root) error {
		var e error
		if data, e = root.ReadFile(path); e != nil {
			return fmt.Errorf("%w %q: %w", ErrReadFile, path, e)
		}
		return nil
	})
	return data, err
}

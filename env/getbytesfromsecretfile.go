package env

const rootPath = "."

/*
GetBytesFromSecretFile возвращает бинарное содержимое файла (Docker secret или из пути по умолчанию).

key - имя переменной окружения без суффикса "_FILE".
*/
func GetBytesFromSecretFile(key, defaultPath string) ([]byte, error) {
	if path := getSecretFileEnv(key); path != "" {
		return readFile(secretsPath, path)
	}
	return readFile(rootPath, defaultPath)
}

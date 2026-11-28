package env

import (
	"os"
	"testing"

	"github.com/vnafikov/common/test/helpers/fshelper"
)

func TestGetStringFromSecretFileOrEnv(t *testing.T) {
	originalSecretsPath := secretsPath
	t.Cleanup(func() { secretsPath = originalSecretsPath })

	tests := map[string]struct {
		secretsPath       string
		init              func() *os.File
		inputKey          string
		inputDefaultValue string
		expected          string
		isErrorExpected   bool
	}{
		"No environment variables and an empty default value are set": {
			secretsPath:       "",
			init:              func() *os.File { return nil },
			inputKey:          "NoEnvs",
			inputDefaultValue: "",
			expected:          "",
			isErrorExpected:   false,
		},
		"No environment variables, but a default value is set": {
			secretsPath:       "",
			init:              func() *os.File { return nil },
			inputKey:          "NoEnvs",
			inputDefaultValue: "DefaultValue",
			expected:          "DefaultValue",
			isErrorExpected:   false,
		},
		"An empty environment variable and a default value are set": {
			secretsPath: "",
			init: func() *os.File {
				initStringEnv(t, "")
				return nil
			},
			inputKey:          "StringEnv-",
			inputDefaultValue: "DefaultValue",
			expected:          "DefaultValue",
			isErrorExpected:   false,
		},
		"A bool environment variable and an empty default value are set": {
			secretsPath: "",
			init: func() *os.File {
				initStringEnv(t, "false")
				return nil
			},
			inputKey:          "StringEnv-false",
			inputDefaultValue: "",
			expected:          "false",
			isErrorExpected:   false,
		},
		"A string environment variable and an empty default value are set": {
			secretsPath: "",
			init: func() *os.File {
				initStringEnv(t, "text")
				return nil
			},
			inputKey:          "StringEnv-text",
			inputDefaultValue: "",
			expected:          "text",
			isErrorExpected:   false,
		},
		"A string environment variable and a default value are set": {
			secretsPath: "",
			init: func() *os.File {
				initStringEnv(t, "content")
				return nil
			},
			inputKey:          "StringEnv-content",
			inputDefaultValue: "DefaultValue",
			expected:          "content",
			isErrorExpected:   false,
		},
		"Only a file environment variable with empty content and a default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnv(t, "") },
			inputKey:          "StringSecretFileEnv-",
			inputDefaultValue: "DefaultValue",
			expected:          "",
			isErrorExpected:   false,
		},
		"Only a file environment variable with bool content and an empty default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnv(t, "false") },
			inputKey:          "StringSecretFileEnv-false",
			inputDefaultValue: "",
			expected:          "false",
			isErrorExpected:   false,
		},
		"Only a file environment variable with string content and an empty default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnv(t, "text") },
			inputKey:          "StringSecretFileEnv-text",
			inputDefaultValue: "",
			expected:          "text",
			isErrorExpected:   false,
		},
		"Only a file environment variable with string content and a default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnv(t, "content") },
			inputKey:          "StringSecretFileEnv-content",
			inputDefaultValue: "DefaultValue",
			expected:          "content",
			isErrorExpected:   false,
		},
		"Only a file environment variable with string content and a default value are set, but the file cannot be read": {
			secretsPath: "./",
			init: func() *os.File {
				initStringSecretFileEnv(t, "unreadable_path", "unreadable")
				return nil
			},
			inputKey:          "StringSecretFileEnv-unreadable",
			inputDefaultValue: "DefaultValue",
			expected:          "",
			isErrorExpected:   true,
		},
		"Environment variables and a default value are set, but the file cannot be read": {
			secretsPath: "./",
			init: func() *os.File {
				initStringEnvs(t, "readable", "unreadable_path")
				return nil
			},
			inputKey:          "StringEnvs-readable",
			inputDefaultValue: "DefaultValue",
			expected:          "",
			isErrorExpected:   true,
		},
		"An empty environment variable, empty content, and a default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnvs(t, "", "") },
			inputKey:          "StringSecretFileAndEnvs-",
			inputDefaultValue: "DefaultValue",
			expected:          "",
			isErrorExpected:   false,
		},
		"An environment variable, empty content, and a default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnvs(t, "env_text", "") },
			inputKey:          "StringSecretFileAndEnvs-env_text",
			inputDefaultValue: "DefaultValue",
			expected:          "",
			isErrorExpected:   false,
		},
		"An environment variable, content, and a default value are set": {
			secretsPath:       "./",
			init:              func() *os.File { return initStringSecretFileAndEnvs(t, "env_content", "file_content") },
			inputKey:          "StringSecretFileAndEnvs-env_content",
			inputDefaultValue: "DefaultValue",
			expected:          "file_content",
			isErrorExpected:   false,
		},
		"An environment variable, content, and a default value are set, but the file cannot be read outside the secrets directory": {
			secretsPath:       originalSecretsPath,
			init:              func() *os.File { return initStringSecretFileAndEnvs(t, "env_readable", "unreadable") },
			inputKey:          "StringSecretFileAndEnvs-env_readable",
			inputDefaultValue: "DefaultValue",
			expected:          "",
			isErrorExpected:   true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Log(name)

			secretsPath = test.secretsPath
			file := test.init()
			if file != nil {
				t.Cleanup(func() { fshelper.DeleteFile(t, file) })
			}

			result, err := GetStringFromSecretFileOrEnv(test.inputKey, test.inputDefaultValue)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("GetStringFromSecretFileOrEnv(%q, %q) error = %q", test.inputKey, test.inputDefaultValue, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("GetStringFromSecretFileOrEnv(%q, %q) expected error, got nil", test.inputKey, test.inputDefaultValue)
			}

			if result != test.expected {
				t.Errorf("GetStringFromSecretFileOrEnv(%q, %q) = %q; want %q", test.inputKey, test.inputDefaultValue, result, test.expected)
			}
		})
	}
}

func initStringEnv(t *testing.T, value string) {
	t.Helper()

	t.Setenv("StringEnv-"+value, value)
}

func initStringSecretFileAndEnv(t *testing.T, content string) *os.File {
	t.Helper()

	tempFile := fshelper.CreateTempFile(t, content)
	initStringSecretFileEnv(t, tempFile.Name(), content)
	return tempFile
}

func initStringSecretFileEnv(t *testing.T, path, content string) {
	t.Helper()

	t.Setenv("StringSecretFileEnv-"+content+"_FILE", path)
}

func initStringEnvs(t *testing.T, value, path string) {
	t.Helper()

	const envPrefix = "StringEnvs-"
	t.Setenv(envPrefix+value, value)
	t.Setenv(envPrefix+value+"_FILE", path)
}

func initStringSecretFileAndEnvs(t *testing.T, value, content string) *os.File {
	t.Helper()

	const envPrefix = "StringSecretFileAndEnvs-"
	t.Setenv(envPrefix+value, value)
	tempFile := fshelper.CreateTempFile(t, content)
	t.Setenv(envPrefix+value+"_FILE", tempFile.Name())
	return tempFile
}

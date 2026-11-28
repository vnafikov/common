package env

import (
	"bytes"
	"os"
	"testing"

	"github.com/vnafikov/common/test/helpers/fshelper"
)

const content = "default content"

func TestGetBytesFromSecretFile(t *testing.T) {
	originalSecretsPath := secretsPath
	t.Cleanup(func() { secretsPath = originalSecretsPath })

	tempFile := fshelper.CreateTempFile(t, content)
	t.Cleanup(func() { fshelper.DeleteFile(t, tempFile) })

	tempFilePath := tempFile.Name()
	tests := map[string]struct {
		secretsPath      string
		init             func() *os.File
		inputKey         string
		inputDefaultPath string
		expected         []byte
		isErrorExpected  bool
	}{
		"No file environment variable and an empty default path are set": {
			secretsPath:      "",
			init:             func() *os.File { return nil },
			inputKey:         "NoEnv",
			inputDefaultPath: "",
			expected:         nil,
			isErrorExpected:  true,
		},
		"No file environment variable, but a default path is set": {
			secretsPath:      "",
			init:             func() *os.File { return nil },
			inputKey:         "NoEnv",
			inputDefaultPath: tempFilePath,
			expected:         []byte(content),
			isErrorExpected:  false,
		},
		"No file environment variable, but a default path is set. The file cannot be read": {
			secretsPath:      "",
			init:             func() *os.File { return nil },
			inputKey:         "NoEnv",
			inputDefaultPath: "unreadable_path",
			expected:         nil,
			isErrorExpected:  true,
		},
		"A file environment variable with empty content and a default path are set": {
			secretsPath:      "./",
			init:             func() *os.File { return initStringSecretFileAndEnv(t, "") },
			inputKey:         "StringSecretFileEnv-",
			inputDefaultPath: tempFilePath,
			expected:         []byte(""),
			isErrorExpected:  false,
		},
		"A file environment variable with bool content and an empty default path are set": {
			secretsPath:      "./",
			init:             func() *os.File { return initStringSecretFileAndEnv(t, "false") },
			inputKey:         "StringSecretFileEnv-false",
			inputDefaultPath: "",
			expected:         []byte("false"),
			isErrorExpected:  false,
		},
		"A file environment variable with string content and an empty default path are set": {
			secretsPath:      "./",
			init:             func() *os.File { return initStringSecretFileAndEnv(t, "text") },
			inputKey:         "StringSecretFileEnv-text",
			inputDefaultPath: "",
			expected:         []byte("text"),
			isErrorExpected:  false,
		},
		"A file environment variable with string content and a default path are set": {
			secretsPath:      "./",
			init:             func() *os.File { return initStringSecretFileAndEnv(t, "content") },
			inputKey:         "StringSecretFileEnv-content",
			inputDefaultPath: tempFilePath,
			expected:         []byte("content"),
			isErrorExpected:  false,
		},
		"A file environment variable with string content and a default path are set, but the file cannot be read": {
			secretsPath: "./",
			init: func() *os.File {
				initStringSecretFileEnv(t, "unreadable_path", "unreadable")
				return nil
			},
			inputKey:         "StringSecretFileEnv-unreadable",
			inputDefaultPath: tempFilePath,
			expected:         nil,
			isErrorExpected:  true,
		},
		"A file environment variable, content, and a default path are set, but the file cannot be read outside the secrets directory": {
			secretsPath:      originalSecretsPath,
			init:             func() *os.File { return initStringSecretFileAndEnv(t, "unreadable") },
			inputKey:         "StringSecretFileEnv-unreadable",
			inputDefaultPath: tempFilePath,
			expected:         nil,
			isErrorExpected:  true,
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

			result, err := GetBytesFromSecretFile(test.inputKey, test.inputDefaultPath)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("GetBytesFromSecretFile(%q, %q) error = %q", test.inputKey, test.inputDefaultPath, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("GetBytesFromSecretFile(%q, %q) expected error, got nil", test.inputKey, test.inputDefaultPath)
			}

			if !bytes.Equal(result, test.expected) {
				t.Errorf("GetBytesFromSecretFile(%q, %q) = %v; want %v", test.inputKey, test.inputDefaultPath, result, test.expected)
			}
		})
	}
}

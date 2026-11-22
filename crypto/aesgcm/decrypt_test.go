package aesgcm_test

import (
	"testing"

	"github.com/vnafikov/common/crypto/aesgcm"
)

func TestDecrypt(t *testing.T) {
	t.Parallel()

	key := []byte("32_bytes_aes_key 46943nv2b12lj1a")
	sealedData, err := aesgcm.Encrypt([]byte("raw text"), key)
	if err != nil {
		t.Fatalf("Encrypt() error = %q", err)
	}

	tests := map[string]struct {
		inputSealedData []byte
		inputKey        []byte
	}{
		"Invalid sealed data": {
			inputSealedData: sealedData[1:],
			inputKey:        key,
		},
		"Too short sealed data": {
			inputSealedData: sealedData[:10],
			inputKey:        key,
		},
		"Too short AES key": {
			inputSealedData: sealedData,
			inputKey:        []byte("too short key"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			if _, err := aesgcm.Decrypt(test.inputSealedData, test.inputKey); err != nil {
				return
			}

			t.Fatal("Decrypt() expected error, got nil")
		})
	}
}

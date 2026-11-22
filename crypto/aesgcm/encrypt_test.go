package aesgcm_test

import (
	"bytes"
	"testing"

	"github.com/vnafikov/common/crypto/aesgcm"
)

func TestEncrypt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputPlaintext  []byte
		inputKey        []byte
		isErrorExpected bool
	}{
		"Raw text": {
			inputPlaintext:  []byte("raw text"),
			inputKey:        []byte("32_bytes_aes_key 46943nv2b12lj1a"),
			isErrorExpected: false,
		},
		"Another raw text": {
			inputPlaintext:  []byte("an0th3Я r4w text!@#"),
			inputKey:        []byte("32 bytes another AES key !@#%$_+"),
			isErrorExpected: false,
		},
		"Too short AES key": {
			inputPlaintext:  []byte("raw text"),
			inputKey:        []byte("too short key"),
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			sealedData, err := aesgcm.Encrypt(test.inputPlaintext, test.inputKey)
			if err != nil {
				if test.isErrorExpected {
					return
				}

				t.Fatalf("Encrypt() error = %q", err)
			}

			if test.isErrorExpected {
				t.Fatal("Encrypt() expected error, got nil")
			}

			inputPlaintext, err := aesgcm.Decrypt(sealedData, test.inputKey)
			if err != nil {
				t.Fatalf("Decrypt() error = %q", err)
			}

			if !bytes.Equal(test.inputPlaintext, inputPlaintext) {
				t.Errorf("Decrypt() = %+v; want %+v", inputPlaintext, test.inputPlaintext)
			}
		})
	}
}

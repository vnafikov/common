package hkdf_test

import (
	"bytes"
	"testing"

	"github.com/vnafikov/common/crypto/hkdf"
)

const info = "info"

var salt = []byte("salt")

func TestDerive(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputKey        []byte
		expected        []byte
		isErrorExpected bool
	}{
		"Derives": {
			inputKey: []byte("0123456789abcdefghijklmnopqrstuv"),
			expected: []byte{
				0xe0, 0xcd, 0x78, 0x72, 0x9b, 0xbf, 0xd0, 0x53, 0x7f, 0x9d, 0x4e, 0xe3, 0x7e, 0xda, 0x38, 0xaa,
				0xd2, 0xa, 0x64, 0x88, 0x4f, 0x3b, 0xd, 0xdf, 0xbb, 0xb1, 0xb0, 0x38, 0x5a, 0x93, 0x7, 0xc0,
			},
			isErrorExpected: false,
		},
		"No derivation key": {
			inputKey:        nil,
			expected:        nil,
			isErrorExpected: true,
		},
		"Empty derivation key": {
			inputKey:        []byte(""),
			expected:        nil,
			isErrorExpected: true,
		},
		"Derivation error": {
			inputKey:        make([]byte, 8161),
			expected:        nil,
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result, err := hkdf.Derive(test.inputKey, salt, info)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Derive() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("Derive() expected error, got nil")
			}

			if !bytes.Equal(result, test.expected) {
				t.Errorf("Derive() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

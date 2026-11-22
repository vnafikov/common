package crypto_test

import (
	"testing"

	"github.com/vnafikov/common/crypto"
)

func TestGenerateBytes(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input       int
		expectedLen int
	}{
		"16 bytes": {
			input:       16,
			expectedLen: 16,
		},
		"32 bytes": {
			input:       32,
			expectedLen: 32,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := crypto.GenerateBytes(test.input)
			resultLen := len(result)
			if resultLen != test.expectedLen {
				t.Errorf("GenerateBytes(%d) = %d; want %d", test.input, resultLen, test.expectedLen)
			}
		})
	}
}

func TestGenerateHex(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input       int
		expectedLen int
	}{
		"16 bytes": {
			input:       16,
			expectedLen: 32,
		},
		"32 bytes": {
			input:       32,
			expectedLen: 64,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := crypto.GenerateHex(test.input)
			resultLen := len(result)
			if resultLen != test.expectedLen {
				t.Errorf("GenerateHex(%d) = %d; want %d", test.input, resultLen, test.expectedLen)
			}
		})
	}
}

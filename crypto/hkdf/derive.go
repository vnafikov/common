package hkdf

import (
	"crypto/hkdf"
	"crypto/sha256"
)

func Derive(key, salt []byte, info string) ([]byte, error) {
	keySize := len(key)
	if keySize == 0 {
		return nil, ErrEmptyDerivationKey
	}
	return hkdf.Key(sha256.New, key, salt, info, keySize)
}

package aesgcm

import "crypto/rand"

func Encrypt(plaintext, key []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	sealedData := gcm.Seal(nonce, nonce, plaintext, nil)
	return sealedData, nil
}

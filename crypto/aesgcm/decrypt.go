package aesgcm

func Decrypt(sealedData, key []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(sealedData) < nonceSize {
		return nil, ErrSealedDataTooShort
	}

	nonce, ciphertext := sealedData[:nonceSize], sealedData[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

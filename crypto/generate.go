package crypto

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateBytes(size int) []byte {
	b := make([]byte, size)
	_, _ = rand.Read(b)
	return b
}

func GenerateHex(size int) string {
	b := GenerateBytes(size)
	return hex.EncodeToString(b)
}

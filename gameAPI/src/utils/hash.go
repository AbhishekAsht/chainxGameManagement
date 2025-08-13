package utils

import (
	"encoding/hex"

	"crypto/rand"

	mrand "math/rand"
	"time"
)

// GenerateReferralCode returns a random 8-character alphanumeric code
func GenerateReferralCode() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seededRand := mrand.New(mrand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 8)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

// GenerateRandomBytes generates n random bytes using crypto/rand
func GenerateRandomBytes(b []byte) (int, error) {
	return rand.Read(b)
}

// BytesToHex converts a byte slice to a hex string
func BytesToHex(b []byte) string {
	return hex.EncodeToString(b)
}

package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

func NewPasswordResetToken() (token string, hash string) {
	token = rand.Text()
	return token, HashPasswordResetToken(token)
}

func HashPasswordResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

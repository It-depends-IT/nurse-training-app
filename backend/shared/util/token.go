package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

func NewOneTimeToken() (token string, hash string) {
	token = rand.Text()
	return token, HashOneTimeToken(token)
}

func HashOneTimeToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

package password

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

func NewToken() (token string, hash string) {
	token = rand.Text()
	return token, HashToken(token)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

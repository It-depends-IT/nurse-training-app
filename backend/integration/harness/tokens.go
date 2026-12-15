package harness

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
)

func TOTP(t testing.TB, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate totp code: %v", err)
	}
	return code
}

func WrongTOTP(t testing.TB, secret string) string {
	t.Helper()
	code := TOTP(t, secret)
	for _, candidate := range []string{"000000", "111111", "222222"} {
		if candidate != code {
			return candidate
		}
	}
	return "333333"
}

type TokenClaims struct {
	jwt.RegisteredClaims
	Purpose string `json:"purpose,omitempty"`
}

func ForgeToken(t testing.TB, secret string, method jwt.SigningMethod, claims TokenClaims) string {
	t.Helper()
	var key any = []byte(secret)
	if method == jwt.SigningMethodNone {
		key = jwt.UnsafeAllowNoneSignatureType
	}
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func AccessClaims(userId string, ttl time.Duration) TokenClaims {
	now := time.Now()
	return TokenClaims{RegisteredClaims: jwt.RegisteredClaims{
		ID:        uuid.NewString(),
		Issuer:    "nurse-training-auth",
		Subject:   userId,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}}
}

func ParseClaims(t testing.TB, token string) TokenClaims {
	t.Helper()
	var claims TokenClaims
	if _, _, err := jwt.NewParser().ParseUnverified(token, &claims); err != nil {
		t.Fatalf("parse token: %v", err)
	}
	return claims
}

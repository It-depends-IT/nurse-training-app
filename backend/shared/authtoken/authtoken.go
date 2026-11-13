package authtoken

import (
	"backend/shared/models"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const Issuer = "nurse-training-auth"

// MinSecretLength is the minimum length of the HMAC signing secret.
const MinSecretLength = 32

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrRevokedToken = errors.New("token has been revoked")
)

type Claims struct {
	jwt.RegisteredClaims
}

// UserID returns the user the token was issued to.
func (c Claims) UserID() (uuid.UUID, error) {
	return uuid.Parse(c.Subject)
}

// Manager issues and verifies HS256 signed JWTs. Revoked tokens are tracked in
// the database, so every service sharing it can verify tokens.
type Manager struct {
	DB     *gorm.DB
	Secret []byte
	TTL    time.Duration
}

func NewManager(db *gorm.DB, secret string, ttl time.Duration) (*Manager, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("JWT secret must be at least %d characters", MinSecretLength)
	}
	return &Manager{
		DB:     db,
		Secret: []byte(secret),
		TTL:    ttl,
	}, nil
}

func (m *Manager) Issue(userID uuid.UUID) (string, Claims, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    Issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.TTL)),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.Secret)
	if err != nil {
		return "", Claims{}, err
	}
	return token, claims, nil
}

// Verify checks the token's signature, expiry and issuer, and that it has not
// been revoked.
func (m *Manager) Verify(token string) (Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
		return m.Secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	var revoked int64
	if err := m.DB.Model(&models.RevokedToken{}).Where("jti = ?", jti).Count(&revoked).Error; err != nil {
		return Claims{}, err
	}
	if revoked > 0 {
		return Claims{}, ErrRevokedToken
	}

	return claims, nil
}

// Revoke rejects the token from now on, and cleans up revocations of tokens
// that have expired since.
func (m *Manager) Revoke(claims Claims) error {
	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return ErrInvalidToken
	}

	if err := m.DB.Where("expires_at <= ?", time.Now()).Delete(&models.RevokedToken{}).Error; err != nil {
		return err
	}

	return m.DB.Create(&models.RevokedToken{JTI: jti, ExpiresAt: claims.ExpiresAt.Time}).Error
}

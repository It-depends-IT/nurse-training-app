package authtoken

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	Issuer       = "nurse-training-auth"
	DefaultTTL   = 24 * time.Hour
	ChallengeTTL = 5 * time.Minute
)

// Token purposes. Access tokens have no purpose, so tokens issued before
// purposes existed stay valid.
const (
	purposeAccess    = ""
	purposeTwoFactor = "two_factor"
)

// MinSecretLength is the minimum length of the HMAC signing secret.
const MinSecretLength = 32

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrRevokedToken = errors.New("token has been revoked")
	ErrInactiveUser = errors.New("user is inactive")
)

type Claims struct {
	jwt.RegisteredClaims
	// Purpose is empty for access tokens. A token is only accepted where its
	// purpose is expected, so a 2FA challenge token cannot authenticate requests.
	Purpose string `json:"purpose,omitempty"`
}

// UserID returns the user the token was issued to.
func (c Claims) UserID() (uuid.UUID, error) {
	return uuid.Parse(c.Subject)
}

// Auth is the authenticated user of a request, with their token's claims.
type Auth struct {
	User   models.User
	Claims Claims
}

type Manager struct {
	DB     *gorm.DB
	Secret []byte
	TTL    time.Duration
}

func NewManager(db *gorm.DB, secret string) (*Manager, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("JWT secret must be at least %d characters", MinSecretLength)
	}
	return &Manager{
		DB:     db,
		Secret: []byte(secret),
		TTL:    DefaultTTL,
	}, nil
}

// Issue creates an access token, which authenticates requests.
func (m *Manager) Issue(userID uuid.UUID) (string, Claims, error) {
	return m.issue(userID, purposeAccess, m.TTL)
}

// IssueTwoFactorChallenge creates a short-lived token proving the user's
// password was verified. It can only be exchanged for an access token
// together with a TOTP code.
func (m *Manager) IssueTwoFactorChallenge(userID uuid.UUID) (string, Claims, error) {
	return m.issue(userID, purposeTwoFactor, ChallengeTTL)
}

func (m *Manager) issue(userID uuid.UUID, purpose string, ttl time.Duration) (string, Claims, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    Issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
		Purpose: purpose,
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.Secret)
	if err != nil {
		return "", Claims{}, err
	}
	return token, claims, nil
}

// Verify checks the access token's signature, expiry and issuer, and that it
// has not been revoked.
func (m *Manager) Verify(token string) (Claims, error) {
	return m.verify(token, purposeAccess)
}

// VerifyTwoFactorChallenge is Verify for tokens from IssueTwoFactorChallenge.
func (m *Manager) VerifyTwoFactorChallenge(token string) (Claims, error) {
	return m.verify(token, purposeTwoFactor)
}

func (m *Manager) verify(token, purpose string) (Claims, error) {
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
	if claims.Purpose != purpose {
		return Claims{}, ErrInvalidToken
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

// Authenticate verifies the token and loads its user, who must still exist
// and be active.
func (m *Manager) Authenticate(token string) (Auth, error) {
	claims, err := m.Verify(token)
	if err != nil {
		return Auth{}, err
	}

	userID, err := claims.UserID()
	if err != nil {
		return Auth{}, ErrInvalidToken
	}

	var user models.User
	if err := m.DB.First(&user, "uuid = ?", userID).Error; err != nil {
		return Auth{}, err
	}
	if user.Status == enums.UserStatusInactive {
		return Auth{}, ErrInactiveUser
	}

	return Auth{User: user, Claims: claims}, nil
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

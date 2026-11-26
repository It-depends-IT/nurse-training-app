package authtoken

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"encoding/json"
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

const (
	purposeAccess              = ""
	purposeTwoFactor           = "two_factor"
	purposePasskeyRegistration = "passkey_registration"
	purposePasskeyLogin        = "passkey_login"
)

const MinSecretLength = 32

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrRevokedToken = errors.New("token has been revoked")
	ErrInactiveUser = errors.New("user is inactive")
)

type Claims struct {
	jwt.RegisteredClaims
	Purpose string          `json:"purpose,omitempty"`
	Session json.RawMessage `json:"session,omitempty"`
}

func (c Claims) UserID() (uuid.UUID, error) {
	return uuid.Parse(c.Subject)
}

type Auth struct {
	User        models.User
	Claims      Claims
	Permissions rbac.Permissions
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

func (m *Manager) Issue(userID uuid.UUID) (string, Claims, error) {
	return m.issue(userID.String(), purposeAccess, nil, m.TTL)
}

func (m *Manager) IssueTwoFactorChallenge(userID uuid.UUID) (string, Claims, error) {
	return m.issue(userID.String(), purposeTwoFactor, nil, ChallengeTTL)
}

func (m *Manager) IssuePasskeyRegistration(userID uuid.UUID, session json.RawMessage) (string, Claims, error) {
	return m.issue(userID.String(), purposePasskeyRegistration, session, ChallengeTTL)
}

func (m *Manager) IssuePasskeyLogin(session json.RawMessage) (string, Claims, error) {
	return m.issue("", purposePasskeyLogin, session, ChallengeTTL)
}

func (m *Manager) issue(subject, purpose string, session json.RawMessage, ttl time.Duration) (string, Claims, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    Issuer,
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
		Purpose: purpose,
		Session: session,
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.Secret)
	if err != nil {
		return "", Claims{}, err
	}
	return token, claims, nil
}

func (m *Manager) Verify(token string) (Claims, error) {
	return m.verify(token, purposeAccess)
}

func (m *Manager) VerifyTwoFactorChallenge(token string) (Claims, error) {
	return m.verify(token, purposeTwoFactor)
}

func (m *Manager) VerifyPasskeyRegistration(token string) (Claims, error) {
	return m.verify(token, purposePasskeyRegistration)
}

func (m *Manager) VerifyPasskeyLogin(token string) (Claims, error) {
	return m.verify(token, purposePasskeyLogin)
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
	if IssuedBeforePasswordChange(claims, user) {
		return Auth{}, ErrRevokedToken
	}

	return Auth{User: user, Claims: claims}, nil
}

func IssuedBeforePasswordChange(claims Claims, user models.User) bool {
	if user.PasswordChangedAt == nil {
		return false
	}
	if claims.IssuedAt == nil {
		return true
	}
	return claims.IssuedAt.Before(user.PasswordChangedAt.Truncate(time.Second))
}

func (m *Manager) Permissions(user models.User) (rbac.Permissions, error) {
	return rbac.Load(m.DB, user)
}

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

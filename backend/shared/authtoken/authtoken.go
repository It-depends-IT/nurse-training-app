package authtoken

import (
	"backend/shared/cache"
	"backend/shared/database"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

const authCacheTTL = 5 * time.Minute

const (
	maxIPAddressLength = 45
	maxUserAgentLength = 512
)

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

type Client struct {
	IPAddress string
	UserAgent string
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
	Cache  *cache.Cache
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

func (m *Manager) Issue(ctx context.Context, userID uuid.UUID, method enums.LoginMethod, client Client) (string, Claims, error) {
	token, claims, err := m.sign(userID.String(), purposeAccess, nil, m.TTL)
	if err != nil {
		return "", Claims{}, err
	}

	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return "", Claims{}, err
	}

	db := m.DB.WithContext(ctx)
	if err := db.Where("expires_at <= ?", time.Now().UTC()).Delete(&models.Token{}).Error; err != nil {
		return "", Claims{}, err
	}

	record := models.Token{
		UUID:        jti,
		UserUUID:    userID,
		LoginMethod: method,
		IPAddress:   truncate(client.IPAddress, maxIPAddressLength),
		UserAgent:   truncate(client.UserAgent, maxUserAgentLength),
		CreatedAt:   claims.IssuedAt.Time.UTC(),
		ExpiresAt:   claims.ExpiresAt.Time.UTC(),
	}
	if err := db.Omit(clause.Associations).Create(&record).Error; err != nil {
		return "", Claims{}, err
	}

	return token, claims, nil
}

func (m *Manager) IssueTwoFactorChallenge(userID uuid.UUID) (string, Claims, error) {
	return m.sign(userID.String(), purposeTwoFactor, nil, ChallengeTTL)
}

func (m *Manager) IssuePasskeyRegistration(userID uuid.UUID, session json.RawMessage) (string, Claims, error) {
	return m.sign(userID.String(), purposePasskeyRegistration, session, ChallengeTTL)
}

func (m *Manager) IssuePasskeyLogin(session json.RawMessage) (string, Claims, error) {
	return m.sign("", purposePasskeyLogin, session, ChallengeTTL)
}

func (m *Manager) sign(subject, purpose string, session json.RawMessage, ttl time.Duration) (string, Claims, error) {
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

func truncate(value string, length int) *string {
	if value == "" {
		return nil
	}
	if runes := []rune(value); len(runes) > length {
		value = string(runes[:length])
	}
	return &value
}

func (m *Manager) Verify(token string) (Claims, error) {
	claims, err := m.verify(token, purposeAccess)
	if err != nil {
		return Claims{}, err
	}

	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	var active int64
	if err := database.Primary(m.DB).Model(&models.Token{}).
		Where("uuid = ?", jti).
		Where("revoked_at IS NULL").
		Count(&active).Error; err != nil {
		return Claims{}, err
	}
	if active == 0 {
		return Claims{}, ErrRevokedToken
	}

	return claims, nil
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

	return claims, nil
}

func (m *Manager) Authenticate(ctx context.Context, token string) (Auth, error) {
	claims, err := m.verify(token, purposeAccess)
	if err != nil {
		return Auth{}, err
	}

	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return Auth{}, ErrInvalidToken
	}
	userID, err := claims.UserID()
	if err != nil {
		return Auth{}, ErrInvalidToken
	}

	ttl := min(authCacheTTL, time.Until(claims.ExpiresAt.Time))
	user, err := cache.Remember(ctx, m.Cache, sessionKey(jti), accountNamespaces(userID), ttl, func() (models.User, error) {
		return m.loadSession(jti, userID, claims)
	})
	if err != nil {
		return Auth{}, err
	}

	return Auth{User: user, Claims: claims}, nil
}

func (m *Manager) loadSession(jti, userID uuid.UUID, claims Claims) (models.User, error) {
	activeToken := m.DB.Session(&gorm.Session{NewDB: true}).Model(&models.Token{}).
		Select("1").
		Where("uuid = ?", jti).
		Where("user_uuid = ?", userID).
		Where("revoked_at IS NULL")

	var user models.User
	err := database.Primary(m.DB).
		Where("uuid = ?", userID).
		Where("EXISTS (?)", activeToken).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, ErrRevokedToken
	}
	if err != nil {
		return models.User{}, err
	}
	if user.Status == enums.UserStatusInactive {
		return models.User{}, ErrInactiveUser
	}
	if IssuedBeforePasswordChange(claims, user) {
		return models.User{}, ErrRevokedToken
	}

	user.PasswordHash = nil
	user.TOTPSecret = nil
	return user, nil
}

const (
	sessionKind     = "session"
	permissionsKind = "permissions"
)

func init() {
	cache.InitKind(sessionKind, permissionsKind)
}

func accountNamespaces(userID uuid.UUID) []string {
	return []string{cache.User(userID), cache.Accounts}
}

func sessionKey(jti uuid.UUID) string {
	return sessionKind + ":" + jti.String()
}

func (m *Manager) ForgetSession(ctx context.Context, jti uuid.UUID) {
	m.Cache.Delete(ctx, sessionKey(jti))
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

func (m *Manager) Permissions(ctx context.Context, user models.User) (rbac.Permissions, error) {
	key := permissionsKind + ":" + user.UUID.String()
	return cache.Remember(ctx, m.Cache, key, accountNamespaces(user.UUID), authCacheTTL, func() (rbac.Permissions, error) {
		return rbac.Load(m.DB, user)
	})
}

func (m *Manager) Revoke(ctx context.Context, claims Claims) error {
	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return ErrInvalidToken
	}

	res := m.DB.WithContext(ctx).Model(&models.Token{}).
		Where("uuid = ?", jti).
		Where("revoked_at IS NULL").
		Update("revoked_at", time.Now().UTC())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRevokedToken
	}
	m.ForgetSession(ctx, jti)
	return nil
}

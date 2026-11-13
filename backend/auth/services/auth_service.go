package services

import (
	"backend/auth/repositories"
	"backend/shared/authtoken"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/password"
	"errors"
	"strings"

	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

const totpIssuer = "Nurse Training"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveUser       = errors.New("user is inactive")
	ErrUnknownCompany     = errors.New("no company is registered for this email domain")
	ErrInvalidTOTP        = errors.New("invalid two-factor code")
	ErrInvalidChallenge   = errors.New("invalid or expired two-factor challenge")
	ErrTOTPEnabled        = errors.New("two-factor authentication is already enabled")
	ErrTOTPNotEnabled     = errors.New("two-factor authentication is not enabled")
	ErrTOTPNotSetUp       = errors.New("two-factor authentication has not been set up")
)

type RegisterInput struct {
	Email     string
	Password  string
	NameFirst *string
	NameLast  *string
}

type LoginResult struct {
	// TwoFactorRequired is set when the credentials are valid but the user has
	// 2FA enabled. Instead of a token, a ChallengeToken is issued, to exchange
	// for a token with LoginTwoFactor.
	TwoFactorRequired bool
	ChallengeToken    string
	User              models.User
	Token             string
	Claims            authtoken.Claims
}

type TOTPSetup struct {
	Secret string
	URL    string
}

type AuthService struct {
	Users  *repositories.UserRepository
	Tokens *authtoken.Manager
}

func NewAuthService(users *repositories.UserRepository, tokens *authtoken.Manager) *AuthService {
	return &AuthService{
		Users:  users,
		Tokens: tokens,
	}
}

// Register creates a user in the company whose domain matches the email.
func (s *AuthService) Register(in RegisterInput) (models.User, error) {
	email := normalizeEmail(in.Email)

	_, domain, _ := strings.Cut(email, "@")
	company, err := s.Users.GetCompanyByDomain(domain)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, ErrUnknownCompany
	}
	if err != nil {
		return models.User{}, err
	}

	hash, err := password.Hash(in.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		NameFirst:    in.NameFirst,
		NameLast:     in.NameLast,
		Email:        email,
		Status:       enums.UserStatusOnboarding,
		CompanyUUID:  company.UUID,
		PasswordHash: &hash,
	}
	if err := s.Users.CreateUser(&user); err != nil {
		return models.User{}, err
	}

	return s.Users.GetUser(user.UUID)
}

// Login verifies the credentials. On success a JWT is issued, or a 2FA
// challenge token when the user has 2FA enabled.
func (s *AuthService) Login(email, pass string) (LoginResult, error) {
	user, err := s.Users.GetUserByEmail(normalizeEmail(email))
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && user.PasswordHash == nil) {
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}

	if ok, err := password.Verify(pass, *user.PasswordHash); err != nil || !ok {
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status == enums.UserStatusInactive {
		return LoginResult{}, ErrInactiveUser
	}

	if user.TOTPEnabled {
		challenge, _, err := s.Tokens.IssueTwoFactorChallenge(user.UUID)
		if err != nil {
			return LoginResult{}, err
		}
		return LoginResult{TwoFactorRequired: true, ChallengeToken: challenge}, nil
	}

	return s.issueToken(user)
}

// LoginTwoFactor exchanges a challenge token from Login and a TOTP code for a
// JWT. The challenge token is revoked, so it can only be used once.
func (s *AuthService) LoginTwoFactor(challenge, code string) (LoginResult, error) {
	claims, err := s.Tokens.VerifyTwoFactorChallenge(challenge)
	if errors.Is(err, authtoken.ErrInvalidToken) || errors.Is(err, authtoken.ErrRevokedToken) {
		return LoginResult{}, ErrInvalidChallenge
	}
	if err != nil {
		return LoginResult{}, err
	}

	userID, err := claims.UserID()
	if err != nil {
		return LoginResult{}, ErrInvalidChallenge
	}
	user, err := s.Users.GetUser(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return LoginResult{}, ErrInvalidChallenge
	}
	if err != nil {
		return LoginResult{}, err
	}

	if user.Status == enums.UserStatusInactive {
		return LoginResult{}, ErrInactiveUser
	}
	// 2FA may have been disabled since the challenge was issued.
	if !user.TOTPEnabled {
		return LoginResult{}, ErrInvalidChallenge
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return LoginResult{}, ErrInvalidTOTP
	}

	if err := s.Tokens.Revoke(claims); err != nil {
		return LoginResult{}, err
	}

	return s.issueToken(user)
}

func (s *AuthService) issueToken(user models.User) (LoginResult, error) {
	token, claims, err := s.Tokens.Issue(user.UUID)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{User: user, Token: token, Claims: claims}, nil
}

// Logout revokes the token, so it is rejected before it expires.
func (s *AuthService) Logout(auth authtoken.Auth) error {
	return s.Tokens.Revoke(auth.Claims)
}

// SetupTOTP generates a new (not yet enabled) TOTP secret for the user.
func (s *AuthService) SetupTOTP(user models.User) (TOTPSetup, error) {
	if user.TOTPEnabled {
		return TOTPSetup{}, ErrTOTPEnabled
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      totpIssuer,
		AccountName: user.Email,
	})
	if err != nil {
		return TOTPSetup{}, err
	}

	secret := key.Secret()
	if err := s.Users.UpdateTOTP(user.UUID, &secret, false); err != nil {
		return TOTPSetup{}, err
	}

	return TOTPSetup{Secret: secret, URL: key.URL()}, nil
}

// EnableTOTP enables 2FA once the user proves they can generate valid codes
// for the secret from SetupTOTP.
func (s *AuthService) EnableTOTP(user models.User, code string) error {
	if user.TOTPEnabled {
		return ErrTOTPEnabled
	}
	if user.TOTPSecret == nil {
		return ErrTOTPNotSetUp
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return ErrInvalidTOTP
	}

	return s.Users.UpdateTOTP(user.UUID, user.TOTPSecret, true)
}

// DisableTOTP turns 2FA off after verifying a current code.
func (s *AuthService) DisableTOTP(user models.User, code string) error {
	if !user.TOTPEnabled {
		return ErrTOTPNotEnabled
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return ErrInvalidTOTP
	}

	return s.Users.UpdateTOTP(user.UUID, nil, false)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

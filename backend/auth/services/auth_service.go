package services

import (
	"backend/auth/repositories"
	"backend/shared/authtoken"
	"backend/shared/models"
	"backend/shared/models/enums"
	"errors"
	"strings"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const totpIssuer = "Nurse Training"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveUser       = errors.New("user is inactive")
	ErrUnknownCompany     = errors.New("no company is registered for this email domain")
	ErrInvalidTOTP        = errors.New("invalid two-factor code")
	ErrTOTPEnabled        = errors.New("two-factor authentication is already enabled")
	ErrTOTPNotEnabled     = errors.New("two-factor authentication is not enabled")
	ErrTOTPNotSetUp       = errors.New("two-factor authentication has not been set up")
)

// dummyHash is compared against when the user does not exist, so that login
// takes the same time whether or not the email is registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type RegisterInput struct {
	Email     string
	Password  string
	NameFirst *string
	NameLast  *string
}

type LoginResult struct {
	// TwoFactorRequired is set when the credentials are valid but the user has
	// 2FA enabled and no code was provided. No token is issued.
	TwoFactorRequired bool
	User              models.User
	Token             string
	Claims            authtoken.Claims
}

// Auth is the authenticated user of a request, with their token's claims.
type Auth struct {
	User   models.User
	Claims authtoken.Claims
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

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}
	hashStr := string(hash)

	user := models.User{
		NameFirst:    in.NameFirst,
		NameLast:     in.NameLast,
		Email:        email,
		Status:       enums.UserStatusOnboarding,
		CompanyUUID:  company.UUID,
		PasswordHash: &hashStr,
	}
	if err := s.Users.CreateUser(&user); err != nil {
		return models.User{}, err
	}

	return s.Users.GetUser(user.UUID)
}

// Login verifies the credentials and, when 2FA is enabled, the TOTP code. On
// success a JWT is issued.
func (s *AuthService) Login(email, password, code string) (LoginResult, error) {
	user, err := s.Users.GetUserByEmail(normalizeEmail(email))
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && user.PasswordHash == nil) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)) != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status == enums.UserStatusInactive {
		return LoginResult{}, ErrInactiveUser
	}

	if user.TOTPEnabled {
		if code == "" {
			return LoginResult{TwoFactorRequired: true}, nil
		}
		if !totp.Validate(code, *user.TOTPSecret) {
			return LoginResult{}, ErrInvalidTOTP
		}
	}

	token, claims, err := s.Tokens.Issue(user.UUID)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{User: user, Token: token, Claims: claims}, nil
}

// Authenticate verifies the token and loads its user, who must still be
// active.
func (s *AuthService) Authenticate(token string) (Auth, error) {
	claims, err := s.Tokens.Verify(token)
	if err != nil {
		return Auth{}, err
	}

	userID, err := claims.UserID()
	if err != nil {
		return Auth{}, authtoken.ErrInvalidToken
	}

	user, err := s.Users.GetUser(userID)
	if err != nil {
		return Auth{}, err
	}
	if user.Status == enums.UserStatusInactive {
		return Auth{}, ErrInactiveUser
	}

	return Auth{User: user, Claims: claims}, nil
}

// Logout revokes the token, so it is rejected before it expires.
func (s *AuthService) Logout(auth Auth) error {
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

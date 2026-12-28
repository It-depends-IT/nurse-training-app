package services

import (
	"backend/auth/repositories"
	"backend/shared/audit"
	"backend/shared/authtoken"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"backend/shared/util"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

const totpIssuer = "Nurse Training"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveUser       = errors.New("user is inactive")
	ErrEmailNotVerified   = errors.New("email address is not verified")
	ErrUnknownCompany     = errors.New("no company is registered for this email domain")
	ErrInvalidTOTP        = errors.New("invalid two-factor code")
	ErrInvalidChallenge   = errors.New("invalid or expired two-factor challenge")
	ErrTOTPEnabled        = errors.New("two-factor authentication is already enabled")
	ErrTOTPNotEnabled     = errors.New("two-factor authentication is not enabled")
	ErrTOTPNotSetUp       = errors.New("two-factor authentication has not been set up")
	ErrTOTPHasPasskeys    = errors.New("remove your passkeys before disabling two-factor authentication")
)

type RegisterInput struct {
	Email     string
	NameFirst *string
	NameLast  *string
	Origin    string
}

type LoginResult struct {
	TwoFactorRequired bool
	ChallengeToken    string
	User              models.User
	Permissions       rbac.Permissions
	Branding          *Branding
	Token             string
	Claims            authtoken.Claims
}

type TOTPSetup struct {
	Secret string
	URL    string
}

type AuthService struct {
	Users         *repositories.UserRepository
	Brandings     *BrandingService
	Passkeys      *repositories.PasskeyRepository
	AuditLogs     *repositories.AuditLogRepository
	Tokens        *authtoken.Manager
	Verifications *EmailVerificationService
}

func NewAuthService(
	users *repositories.UserRepository,
	brandings *BrandingService,
	passkeys *repositories.PasskeyRepository,
	auditLogs *repositories.AuditLogRepository,
	tokens *authtoken.Manager,
	verifications *EmailVerificationService,
) *AuthService {
	return &AuthService{
		Users:         users,
		Brandings:     brandings,
		Passkeys:      passkeys,
		AuditLogs:     auditLogs,
		Tokens:        tokens,
		Verifications: verifications,
	}
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (models.User, error) {
	email := normalizeEmail(in.Email)

	_, domain, _ := strings.Cut(email, "@")
	company, err := s.Users.GetCompanyByDomain(domain)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, ErrUnknownCompany
	}
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		NameFirst:   in.NameFirst,
		NameLast:    in.NameLast,
		Email:       email,
		Status:      enums.UserStatusOnboarding,
		CompanyUUID: company.UUID,
	}
	verification := s.Verifications.newEmailVerification(in.Origin, time.Now().UTC())
	if err := s.Users.CreateUser(ctx, &user, &verification); err != nil {
		return models.User{}, err
	}

	s.Verifications.queue(ctx, verification)

	return s.Users.GetUser(user.UUID)
}

func (s *AuthService) Login(ctx context.Context, email, pass string, client authtoken.Client) (LoginResult, error) {
	email = normalizeEmail(email)

	user, err := s.Users.GetUserByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, nil, email, ErrInvalidCredentials)
	}
	if err != nil {
		return LoginResult{}, err
	}
	if user.PasswordHash == nil {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &user, email, ErrInvalidCredentials)
	}

	if ok, err := util.VerifyPassword(pass, *user.PasswordHash); err != nil || !ok {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &user, email, ErrInvalidCredentials)
	}
	if err := checkCanLogIn(user); err != nil {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &user, email, err)
	}

	if user.TOTPEnabled {
		challenge, _, err := s.Tokens.IssueTwoFactorChallenge(user.UUID)
		if err != nil {
			return LoginResult{}, err
		}
		return LoginResult{TwoFactorRequired: true, ChallengeToken: challenge}, nil
	}

	return s.issueToken(ctx, user, client)
}

func (s *AuthService) LoginTwoFactor(ctx context.Context, challenge, code string, client authtoken.Client) (LoginResult, error) {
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

	if err := checkCanLogIn(user); err != nil {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &user, user.Email, err)
	}
	// 2FA may have been disabled since the challenge was issued.
	if !user.TOTPEnabled {
		return LoginResult{}, ErrInvalidChallenge
	}

	if authtoken.IssuedBeforePasswordChange(claims, user) {
		return LoginResult{}, ErrInvalidChallenge
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &user, user.Email, ErrInvalidTOTP)
	}

	return s.issueToken(ctx, user, client)
}

func loginFailed(ctx context.Context, auditLogs *repositories.AuditLogRepository, user *models.User, email string, reason error) error {
	if err := auditLogs.CreateLoginFailure(ctx, user, email, reason.Error()); err != nil {
		return fmt.Errorf("record failed login: %w", err)
	}
	return reason
}

func checkCanLogIn(user models.User) error {
	if user.Status == enums.UserStatusInactive {
		return ErrInactiveUser
	}
	if user.EmailVerifiedAt == nil {
		return ErrEmailNotVerified
	}
	return nil
}

func (s *AuthService) issueToken(ctx context.Context, user models.User, client authtoken.Client) (LoginResult, error) {
	permissions, err := s.Tokens.Permissions(context.Background(), user)
	if err != nil {
		return LoginResult{}, err
	}

	branding, err := s.Brandings.GetBranding(user.CompanyUUID)
	if err != nil {
		return LoginResult{}, err
	}

	token, claims, err := s.Tokens.Issue(audit.WithActor(ctx, user), user.UUID, enums.LoginMethodPassword, client)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{User: user, Permissions: permissions, Branding: branding, Token: token, Claims: claims}, nil
}

func (s *AuthService) Branding(user models.User) (*Branding, error) {
	return s.Brandings.GetBranding(user.CompanyUUID)
}

func (s *AuthService) Logout(ctx context.Context, auth authtoken.Auth) error {
	err := s.Tokens.Revoke(ctx, auth.Claims)
	// A concurrent logout already revoked it.
	if errors.Is(err, authtoken.ErrRevokedToken) {
		return nil
	}
	return err
}

func (s *AuthService) SetupTOTP(ctx context.Context, user models.User) (TOTPSetup, error) {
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
	if err := s.Users.UpdateTOTP(ctx, user.UUID, &secret, false); err != nil {
		return TOTPSetup{}, err
	}

	return TOTPSetup{Secret: secret, URL: key.URL()}, nil
}

func (s *AuthService) EnableTOTP(ctx context.Context, user models.User, code string) error {
	user, err := s.Users.GetUserWithSecrets(user.UUID)
	if err != nil {
		return err
	}
	if user.TOTPEnabled {
		return ErrTOTPEnabled
	}
	if user.TOTPSecret == nil {
		return ErrTOTPNotSetUp
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return ErrInvalidTOTP
	}

	return s.Users.UpdateTOTP(ctx, user.UUID, user.TOTPSecret, true)
}

func (s *AuthService) DisableTOTP(ctx context.Context, user models.User, code string) error {
	user, err := s.Users.GetUserWithSecrets(user.UUID)
	if err != nil {
		return err
	}
	if !user.TOTPEnabled {
		return ErrTOTPNotEnabled
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return ErrInvalidTOTP
	}

	// Adding a passkey requires 2FA, so keep it enabled while passkeys exist.
	passkeys, err := s.Passkeys.CountPasskeys(user.UUID)
	if err != nil {
		return err
	}
	if passkeys > 0 {
		return ErrTOTPHasPasskeys
	}

	return s.Users.UpdateTOTP(ctx, user.UUID, nil, false)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

package services

import (
	"backend/auth/repositories"
	"backend/shared/audit"
	"backend/shared/authtoken"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/util"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

var (
	ErrInvalidPassword      = errors.New("invalid password")
	ErrPasskeyRequiresTOTP  = errors.New("two-factor authentication must be enabled before adding a passkey")
	ErrInvalidPasskey       = errors.New("invalid passkey")
	ErrInvalidPasskeyToken  = errors.New("invalid or expired passkey challenge")
	ErrPasskeyAlreadyExists = errors.New("this passkey is already registered")
)

type PasskeyCeremony[T any] struct {
	Options *T
	Token   string
}

type PasskeyService struct {
	Passkeys  *repositories.PasskeyRepository
	Users     *repositories.UserRepository
	AuditLogs *repositories.AuditLogRepository
	Brandings *BrandingService
	Tokens    *authtoken.Manager
	WebAuthn  *webauthn.WebAuthn
}

func NewPasskeyService(passkeys *repositories.PasskeyRepository, users *repositories.UserRepository, auditLogs *repositories.AuditLogRepository, brandings *BrandingService, tokens *authtoken.Manager, webAuthn *webauthn.WebAuthn) *PasskeyService {
	return &PasskeyService{
		Passkeys:  passkeys,
		Users:     users,
		AuditLogs: auditLogs,
		Brandings: brandings,
		Tokens:    tokens,
		WebAuthn:  webAuthn,
	}
}

func (s *PasskeyService) GetPasskeys(user models.User) ([]models.Passkey, error) {
	return s.Passkeys.GetPasskeys(user.UUID)
}

func (s *PasskeyService) DeletePasskey(ctx context.Context, user models.User, id uuid.UUID) error {
	return s.Passkeys.DeletePasskey(ctx, user.UUID, id)
}

func (s *PasskeyService) BeginRegistration(user models.User, pass, code string) (PasskeyCeremony[protocol.CredentialCreation], error) {
	user, err := s.Users.GetUserWithSecrets(user.UUID)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialCreation]{}, err
	}
	if !user.TOTPEnabled {
		return PasskeyCeremony[protocol.CredentialCreation]{}, ErrPasskeyRequiresTOTP
	}
	if user.PasswordHash == nil {
		return PasskeyCeremony[protocol.CredentialCreation]{}, ErrInvalidPassword
	}
	if ok, err := util.VerifyPassword(pass, *user.PasswordHash); err != nil || !ok {
		return PasskeyCeremony[protocol.CredentialCreation]{}, ErrInvalidPassword
	}
	if !totp.Validate(code, *user.TOTPSecret) {
		return PasskeyCeremony[protocol.CredentialCreation]{}, ErrInvalidTOTP
	}

	owner, err := s.passkeyUser(user)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialCreation]{}, err
	}

	exclusions := make([]protocol.CredentialDescriptor, len(owner.credentials))
	for i, credential := range owner.credentials {
		exclusions[i] = credential.Descriptor()
	}

	creation, session, err := s.WebAuthn.BeginRegistration(owner,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(exclusions),
	)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialCreation]{}, err
	}

	sessionJSON, err := json.Marshal(session)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialCreation]{}, err
	}
	token, _, err := s.Tokens.IssuePasskeyRegistration(user.UUID, sessionJSON)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialCreation]{}, err
	}

	return PasskeyCeremony[protocol.CredentialCreation]{Options: creation, Token: token}, nil
}

func (s *PasskeyService) FinishRegistration(ctx context.Context, user models.User, token, name string, response []byte) (models.Passkey, error) {
	claims, err := s.Tokens.VerifyPasskeyRegistration(token)
	if errors.Is(err, authtoken.ErrInvalidToken) || errors.Is(err, authtoken.ErrRevokedToken) {
		return models.Passkey{}, ErrInvalidPasskeyToken
	}
	if err != nil {
		return models.Passkey{}, err
	}
	if claims.Subject != user.UUID.String() {
		return models.Passkey{}, ErrInvalidPasskeyToken
	}
	// 2FA may have been disabled since the registration was started.
	if !user.TOTPEnabled {
		return models.Passkey{}, ErrPasskeyRequiresTOTP
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(claims.Session, &session); err != nil {
		return models.Passkey{}, ErrInvalidPasskeyToken
	}

	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return models.Passkey{}, ErrInvalidPasskey
	}

	owner, err := s.passkeyUser(user)
	if err != nil {
		return models.Passkey{}, err
	}

	credential, err := s.WebAuthn.CreateCredential(owner, session, parsed)
	if err != nil {
		return models.Passkey{}, ErrInvalidPasskey
	}

	credentialJSON, err := json.Marshal(credential)
	if err != nil {
		return models.Passkey{}, err
	}

	passkey := models.Passkey{
		UserUUID:     user.UUID,
		Name:         strings.TrimSpace(name),
		CredentialID: credential.ID,
		Credential:   credentialJSON,
	}
	if err := s.Passkeys.CreatePasskey(ctx, &passkey); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return models.Passkey{}, ErrPasskeyAlreadyExists
		}
		return models.Passkey{}, err
	}

	return passkey, nil
}

func (s *PasskeyService) BeginLogin() (PasskeyCeremony[protocol.CredentialAssertion], error) {
	assertion, session, err := s.WebAuthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return PasskeyCeremony[protocol.CredentialAssertion]{}, err
	}

	sessionJSON, err := json.Marshal(session)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialAssertion]{}, err
	}
	token, _, err := s.Tokens.IssuePasskeyLogin(sessionJSON)
	if err != nil {
		return PasskeyCeremony[protocol.CredentialAssertion]{}, err
	}

	return PasskeyCeremony[protocol.CredentialAssertion]{Options: assertion, Token: token}, nil
}

func (s *PasskeyService) FinishLogin(ctx context.Context, token string, response []byte, client authtoken.Client) (LoginResult, error) {
	claims, err := s.Tokens.VerifyPasskeyLogin(token)
	if errors.Is(err, authtoken.ErrInvalidToken) || errors.Is(err, authtoken.ErrRevokedToken) {
		return LoginResult{}, ErrInvalidPasskeyToken
	}
	if err != nil {
		return LoginResult{}, err
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(claims.Session, &session); err != nil {
		return LoginResult{}, ErrInvalidPasskeyToken
	}

	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return LoginResult{}, ErrInvalidPasskey
	}

	var owner *passkeyUser
	findOwner := func(_, userHandle []byte) (webauthn.User, error) {
		userID, err := uuid.FromBytes(userHandle)
		if err != nil {
			return nil, err
		}
		user, err := s.Users.GetUser(userID)
		if err != nil {
			return nil, err
		}
		owner, err = s.passkeyUser(user)
		return owner, err
	}

	_, credential, err := s.WebAuthn.ValidatePasskeyLogin(findOwner, session, parsed)
	if err != nil || credential.Authenticator.CloneWarning {
		if owner == nil {
			return LoginResult{}, loginFailed(ctx, s.AuditLogs, nil, "", ErrInvalidPasskey)
		}
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &owner.user, owner.user.Email, ErrInvalidPasskey)
	}
	if err := checkCanLogIn(owner.user); err != nil {
		return LoginResult{}, loginFailed(ctx, s.AuditLogs, &owner.user, owner.user.Email, err)
	}
	ctx = audit.WithActor(ctx, owner.user)

	// Store the new sign count and flags.
	credentialJSON, err := json.Marshal(credential)
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.Passkeys.UpdatePasskeyCredential(ctx, owner.user.UUID, credential.ID, credentialJSON); err != nil {
		return LoginResult{}, err
	}

	permissions, err := s.Tokens.Permissions(context.Background(), owner.user)
	if err != nil {
		return LoginResult{}, err
	}

	branding, err := s.Brandings.GetBranding(owner.user.CompanyUUID)
	if err != nil {
		return LoginResult{}, err
	}

	accessToken, accessClaims, err := s.Tokens.Issue(ctx, owner.user.UUID, enums.LoginMethodPasskey, client)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{User: owner.user, Permissions: permissions, Branding: branding, Token: accessToken, Claims: accessClaims}, nil
}

func (s *PasskeyService) passkeyUser(user models.User) (*passkeyUser, error) {
	passkeys, err := s.Passkeys.GetPasskeys(user.UUID)
	if err != nil {
		return nil, err
	}

	credentials := make([]webauthn.Credential, len(passkeys))
	for i, passkey := range passkeys {
		if err := json.Unmarshal(passkey.Credential, &credentials[i]); err != nil {
			return nil, err
		}
	}

	return &passkeyUser{user: user, credentials: credentials}, nil
}

type passkeyUser struct {
	user        models.User
	credentials []webauthn.Credential
}

func (u *passkeyUser) WebAuthnID() []byte {
	return u.user.UUID[:]
}

func (u *passkeyUser) WebAuthnName() string {
	return u.user.Email
}

func (u *passkeyUser) WebAuthnDisplayName() string {
	var names []string
	if u.user.NameFirst != nil {
		names = append(names, *u.user.NameFirst)
	}
	if u.user.NameLast != nil {
		names = append(names, *u.user.NameLast)
	}
	if len(names) == 0 {
		return u.user.Email
	}
	return strings.Join(names, " ")
}

func (u *passkeyUser) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}

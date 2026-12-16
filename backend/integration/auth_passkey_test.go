package integration

import (
	"backend/integration/harness"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func beginPasskeyRegistration(t *testing.T, env *harness.Env, user *harness.User, secret string) (harness.Object, string) {
	t.Helper()
	body := env.Auth(t, user.Token).Post("/passkeys/register/begin", H{"password": user.Password, "code": harness.TOTP(t, secret)}).
		Expect(http.StatusOK).Object()
	return body.Obj("options"), body.Str("challenge_token")
}

func registerPasskey(t *testing.T, env *harness.Env, user *harness.User, secret string) (*harness.Authenticator, harness.Object) {
	t.Helper()
	authenticator := harness.NewAuthenticator(t)
	options, challenge := beginPasskeyRegistration(t, env, user, secret)
	passkey := env.Auth(t, user.Token).Post("/passkeys/register/finish", H{
		"challenge_token": challenge,
		"name":            "  Work laptop  ",
		"credential":      authenticator.Register(t, options),
	}).Expect(http.StatusCreated).Object()
	return authenticator, passkey
}

func passkeyLogin(t *testing.T, env *harness.Env, authenticator *harness.Authenticator) *harness.Response {
	t.Helper()
	begin := env.Auth(t, "").Post("/passkey/login", nil).Expect(http.StatusOK).Object()
	return env.Auth(t, "").Post("/passkey/complete-login", H{
		"challenge_token": begin.Str("challenge_token"),
		"credential":      authenticator.Login(t, begin.Obj("options")),
	})
}

func TestPasskeyRegistrationRequiresTwoFactor(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	user := env.NewUser(t, env.NewCompany(t))

	env.Auth(t, user.Token).Post("/passkeys/register/begin", H{"password": user.Password, "code": "123456"}).
		ExpectProblem(http.StatusConflict, "two-factor authentication must be enabled before adding a passkey")

	// An empty list is an empty array.
	if got := strings.TrimSpace(string(env.Auth(t, user.Token).Get("/passkeys").Expect(http.StatusOK).Body)); got != "[]" {
		t.Fatalf("expected [], got %s", got)
	}
}

func TestPasskeyRegistrationRejections(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	secret := enableTwoFactor(t, env, user.Token)
	auth := env.Auth(t, user.Token)

	auth.Post("/passkeys/register/begin", H{"password": "wrong-password", "code": harness.TOTP(t, secret)}).
		ExpectProblem(http.StatusUnprocessableEntity, "invalid password")
	auth.Post("/passkeys/register/begin", H{"password": user.Password, "code": harness.WrongTOTP(t, secret)}).
		ExpectProblem(http.StatusUnprocessableEntity, "invalid two-factor code")

	options, challenge := beginPasskeyRegistration(t, env, user, secret)
	publicKey := options.Obj("publicKey")
	userId, _ := base64.RawURLEncoding.DecodeString(publicKey.Obj("user").Str("id"))
	if parsed, err := uuid.FromBytes(userId); err != nil || parsed.String() != user.UUID {
		t.Fatalf("the WebAuthn user handle is the user's UUID, got %q", publicKey.Obj("user").Str("id"))
	}
	selection := publicKey.Obj("authenticatorSelection")
	if publicKey.Obj("rp").Str("id") != "localhost" || publicKey.Obj("user").Str("name") != user.Email ||
		selection.Str("residentKey") != "required" || selection.Str("userVerification") != "required" || publicKey.Str("challenge") == "" {
		t.Fatalf("unexpected creation options: %v", publicKey)
	}
	if claims := harness.ParseClaims(t, challenge); claims.Purpose != "passkey_registration" || claims.Subject != user.UUID {
		t.Fatalf("unexpected challenge token: %+v", claims)
	}

	authenticator := harness.NewAuthenticator(t)
	credential := authenticator.Register(t, options)

	finish := func(body H) *harness.Response { return auth.Post("/passkeys/register/finish", body) }
	finish(H{"challenge_token": challenge, "name": "Key", "credential": H{"id": "x"}}).ExpectProblem(http.StatusUnprocessableEntity, "invalid passkey")
	finish(H{"challenge_token": "garbage", "name": "Key", "credential": credential}).ExpectProblem(http.StatusUnprocessableEntity, "invalid or expired passkey challenge")
	finish(H{"challenge_token": challenge, "name": "", "credential": credential}).Expect(http.StatusUnprocessableEntity)

	// A credential for another origin.
	phishing := harness.NewAuthenticator(t)
	phishing.Origin = "https://evil.example"
	finish(H{"challenge_token": challenge, "name": "Key", "credential": phishing.Register(t, options)}).ExpectProblem(http.StatusUnprocessableEntity, "invalid passkey")

	// A credential that answers another challenge.
	otherOptions, _ := beginPasskeyRegistration(t, env, user, secret)
	finish(H{"challenge_token": challenge, "name": "Key", "credential": harness.NewAuthenticator(t).Register(t, otherOptions)}).ExpectProblem(http.StatusUnprocessableEntity, "invalid passkey")

	// Another user's challenge.
	stranger := env.NewUser(t, company)
	env.Auth(t, stranger.Token).Post("/passkeys/register/finish", H{"challenge_token": challenge, "name": "Key", "credential": credential}).
		ExpectProblem(http.StatusUnprocessableEntity, "invalid or expired passkey challenge")

	// The rejected attempts didn't use the challenge up.
	finish(H{"challenge_token": challenge, "name": "Key", "credential": credential}).Expect(http.StatusCreated)
}

func TestPasskeyLifecycle(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	secret := enableTwoFactor(t, env, user.Token)
	auth := env.Auth(t, user.Token)

	authenticator, passkey := registerPasskey(t, env, user, secret)
	if passkey.Str("name") != "Work laptop" || passkey.Str("user_uuid") != user.UUID || !passkey.IsNull("last_used") {
		t.Fatalf("unexpected passkey: %v", passkey)
	}
	for _, secretField := range []string{"credential", "credential_id"} {
		if passkey.Has(secretField) {
			t.Fatalf("the passkey response leaks %s", secretField)
		}
	}
	if list := auth.Get("/passkeys").Expect(http.StatusOK).Objects(); len(list) != 1 || list[0].Str("uuid") != passkey.Str("uuid") {
		t.Fatalf("expected the new passkey in the list, got %v", list)
	}

	// The same authenticator can't be registered twice.
	options, challenge := beginPasskeyRegistration(t, env, user, secret)
	auth.Post("/passkeys/register/finish", H{"challenge_token": challenge, "name": "Again", "credential": authenticator.Register(t, options)}).
		ExpectProblem(http.StatusConflict, "this passkey is already registered")

	// A passkey replaces both the password and the 2FA code.
	res := passkeyLogin(t, env, authenticator).Expect(http.StatusOK)
	token := res.SessionToken()
	if login := res.Object(); login.Bool("two_factor_required") || login.Obj("user").Str("uuid") != user.UUID {
		t.Fatalf("a passkey login sets the session cookie and returns the user: %v", login)
	}
	var session harness.Object
	for _, s := range env.Auth(t, token).Get("/sessions").Expect(http.StatusOK).Objects() {
		if s.Bool("current") {
			session = s
		}
	}
	if session.Str("login_method") != "PASSKEY" {
		t.Fatalf("the session must record the passkey login: %v", session)
	}
	if list := auth.Get("/passkeys").Expect(http.StatusOK).Objects(); list[0].IsNull("last_used") {
		t.Fatalf("last_used is set by a login: %v", list)
	}
	passkeyLogin(t, env, authenticator).Expect(http.StatusOK)

	// A signature counter that didn't increase points to a cloned authenticator.
	authenticator.SignCount--
	passkeyLogin(t, env, authenticator).ExpectProblem(http.StatusUnauthorized, "invalid passkey")
	authenticator.SignCount += 5

	// An assertion for another challenge, or from another key with the same ID.
	first := env.Auth(t, "").Post("/passkey/login", nil).Expect(http.StatusOK).Object()
	second := env.Auth(t, "").Post("/passkey/login", nil).Expect(http.StatusOK).Object()
	env.Auth(t, "").Post("/passkey/complete-login", H{"challenge_token": second.Str("challenge_token"), "credential": authenticator.Login(t, first.Obj("options"))}).
		ExpectProblem(http.StatusUnauthorized, "invalid passkey")
	impostor := harness.NewAuthenticator(t)
	impostor.CredentialID, impostor.UserHandle, impostor.SignCount = authenticator.CredentialID, authenticator.UserHandle, 1000
	passkeyLogin(t, env, impostor).ExpectProblem(http.StatusUnauthorized, "invalid passkey")
	env.Auth(t, "").Post("/passkey/complete-login", H{"challenge_token": "garbage", "credential": authenticator.Login(t, first.Obj("options"))}).
		ExpectProblem(http.StatusUnauthorized, "invalid or expired passkey challenge")

	// 2FA stays on while passkeys exist.
	auth.Post("/2fa/disable", H{"code": harness.TOTP(t, secret)}).ExpectProblem(http.StatusConflict, "remove your passkeys before disabling two-factor authentication")

	// Only the owner can delete a passkey.
	stranger := env.NewUser(t, company)
	env.Auth(t, stranger.Token).Delete("/passkeys/"+passkey.Str("uuid")).ExpectProblem(http.StatusNotFound, "passkey not found")
	auth.Delete("/passkeys/" + passkey.Str("uuid")).Expect(http.StatusNoContent)
	auth.Delete("/passkeys/" + passkey.Str("uuid")).Expect(http.StatusNotFound)

	passkeyLogin(t, env, authenticator).ExpectProblem(http.StatusUnauthorized, "invalid passkey")
	auth.Post("/2fa/disable", H{"code": harness.TOTP(t, secret)}).Expect(http.StatusNoContent)
}

func TestPasskeyLoginOfInactiveUser(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	secret := enableTwoFactor(t, env, user.Token)
	authenticator, _ := registerPasskey(t, env, user, secret)

	env.AdminCMS(t).Put("/users/"+user.UUID, H{"email": user.Email, "status": "INACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK)
	passkeyLogin(t, env, authenticator).ExpectProblem(http.StatusForbidden, "user is inactive")
}

func TestPasskeyLoginChallengeExpiresAfterFiveMinutes(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)

	begin := env.Auth(t, "").Post("/passkey/login", nil).Expect(http.StatusOK).Object()
	claims := harness.ParseClaims(t, begin.Str("challenge_token"))
	if claims.Purpose != "passkey_login" || claims.Subject != "" || claims.ExpiresAt.Sub(claims.IssuedAt.Time) != 5*time.Minute {
		t.Fatalf("a passkey login challenge is an anonymous 5 minute token: %+v", claims)
	}
	options := begin.Obj("options").Obj("publicKey")
	if options.Str("rpId") != "localhost" || options.Str("userVerification") != "required" || options.Has("allowCredentials") {
		t.Fatalf("a discoverable login doesn't name credentials: %v", options)
	}
}

package integration

import (
	"backend/integration/harness"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// enableTwoFactor sets up and enables 2FA and returns the secret.
func enableTwoFactor(t *testing.T, env *harness.Env, token string) string {
	t.Helper()
	secret := env.Auth(t, token).Post("/2fa/setup", nil).Expect(http.StatusOK).Object().Str("secret")
	env.Auth(t, token).Post("/2fa/enable", H{"code": harness.TOTP(t, secret)}).Expect(http.StatusNoContent)
	return secret
}

func challengeFor(t *testing.T, env *harness.Env, user *harness.User) string {
	t.Helper()
	body := env.Auth(t, "").Post("/login", H{"email": user.Email, "password": user.Password}).Expect(http.StatusOK).Object()
	if !body.Bool("two_factor_required") || body.Str("challenge_token") == "" || body.Has("token") || body.Has("user") {
		t.Fatalf("expected only a 2FA challenge, got %v", body)
	}
	return body.Str("challenge_token")
}

func TestTwoFactorLifecycle(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	auth := env.Auth(t, user.Token)

	setup := auth.Post("/2fa/setup", nil).Expect(http.StatusOK).Object()
	secret := setup.Str("secret")
	otpURL, err := url.Parse(setup.Str("url"))
	if err != nil || otpURL.Scheme != "otpauth" || otpURL.Host != "totp" ||
		otpURL.Query().Get("secret") != secret || otpURL.Query().Get("issuer") != "Nurse Training" ||
		!strings.Contains(otpURL.Path, user.Email) {
		t.Fatalf("unexpected otpauth url %q", setup.Str("url"))
	}

	// Setting up alone doesn't enable it.
	if auth.Get("/me").Expect(http.StatusOK).Object().Bool("totp_enabled") {
		t.Fatal("2FA must stay disabled until it is confirmed")
	}
	env.Login(t, user.Email, user.Password)

	// A second setup replaces the secret: only the newest one can enable 2FA.
	newer := auth.Post("/2fa/setup", nil).Expect(http.StatusOK).Object().Str("secret")
	if newer == secret {
		t.Fatal("every setup generates a new secret")
	}

	auth.Post("/2fa/enable", H{"code": harness.WrongTOTP(t, newer)}).ExpectProblem(http.StatusUnprocessableEntity, "invalid two-factor code")
	auth.Post("/2fa/enable", H{"code": "12345"}).Expect(http.StatusUnprocessableEntity)
	auth.Post("/2fa/enable", H{"code": "abcdef"}).Expect(http.StatusUnprocessableEntity)
	auth.Post("/2fa/enable", H{"code": harness.TOTP(t, newer)}).Expect(http.StatusNoContent)

	if !auth.Get("/me").Expect(http.StatusOK).Object().Bool("totp_enabled") {
		t.Fatal("totp_enabled must be true once 2FA is enabled")
	}
	auth.Post("/2fa/setup", nil).ExpectProblem(http.StatusConflict, "two-factor authentication is already enabled")
	auth.Post("/2fa/enable", H{"code": harness.TOTP(t, newer)}).ExpectProblem(http.StatusConflict, "already enabled")

	// Logging in now takes two steps.
	challenge := challengeFor(t, env, user)
	claims := harness.ParseClaims(t, challenge)
	if claims.Purpose != "two_factor" || claims.ExpiresAt.Sub(claims.IssuedAt.Time) != 5*time.Minute {
		t.Fatalf("a challenge is a 5 minute two_factor token: %+v", claims)
	}
	// The challenge is no access token.
	env.Auth(t, challenge).Get("/me").Expect(http.StatusUnauthorized)
	env.CMS(t, challenge).Get("/modules").Expect(http.StatusUnauthorized)

	public := env.Auth(t, "")
	public.Post("/login/2fa", H{"challenge_token": challenge, "code": harness.WrongTOTP(t, newer)}).ExpectProblem(http.StatusUnauthorized, "invalid two-factor code")
	public.Post("/login/2fa", H{"challenge_token": "garbage", "code": harness.TOTP(t, newer)}).ExpectProblem(http.StatusUnauthorized, "invalid or expired two-factor challenge")
	public.Post("/login/2fa", H{"challenge_token": user.Token, "code": harness.TOTP(t, newer)}).Expect(http.StatusUnauthorized)
	public.Post("/login/2fa", H{"challenge_token": challenge, "code": "1234567"}).Expect(http.StatusUnprocessableEntity)

	expired := claims
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Second))
	public.Post("/login/2fa", H{
		"challenge_token": harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, expired),
		"code":            harness.TOTP(t, newer),
	}).Expect(http.StatusUnauthorized)

	login := public.Post("/login/2fa", H{"challenge_token": challenge, "code": harness.TOTP(t, newer)}).Expect(http.StatusOK).Object()
	if login.Str("token") == "" || login.Obj("user").Str("uuid") != user.UUID {
		t.Fatalf("a completed 2FA login returns a token and the user: %v", login)
	}
	env.Courses(t, login.Str("token")).Get("/modules").Expect(http.StatusOK)

	// Disabling needs a valid code.
	pending := challengeFor(t, env, user)
	auth.Post("/2fa/disable", H{"code": harness.WrongTOTP(t, newer)}).ExpectProblem(http.StatusUnprocessableEntity, "invalid two-factor code")
	auth.Post("/2fa/disable", H{"code": harness.TOTP(t, newer)}).Expect(http.StatusNoContent)
	auth.Post("/2fa/disable", H{"code": harness.TOTP(t, newer)}).ExpectProblem(http.StatusConflict, "two-factor authentication is not enabled")

	// A challenge issued before 2FA was disabled is no longer accepted.
	public.Post("/login/2fa", H{"challenge_token": pending, "code": harness.TOTP(t, newer)}).Expect(http.StatusUnauthorized)
	env.Login(t, user.Email, user.Password)
}

func TestTwoFactorCannotBeEnabledWithoutSetup(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	user := env.NewUser(t, env.NewCompany(t))

	env.Auth(t, user.Token).Post("/2fa/enable", H{"code": "123456"}).ExpectProblem(http.StatusConflict, "two-factor authentication has not been set up")
	env.Auth(t, user.Token).Post("/2fa/disable", H{"code": "123456"}).ExpectProblem(http.StatusConflict, "not enabled")
	env.Auth(t, "").Post("/2fa/setup", nil).Expect(http.StatusUnauthorized)
}

func TestTwoFactorChallengeOfDeactivatedUser(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	secret := enableTwoFactor(t, env, user.Token)

	challenge := challengeFor(t, env, user)
	env.AdminCMS(t).Put("/users/"+user.UUID, H{"email": user.Email, "status": "INACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK)

	env.Auth(t, "").Post("/login/2fa", H{"challenge_token": challenge, "code": harness.TOTP(t, secret)}).ExpectProblem(http.StatusForbidden, "user is inactive")
	// The deactivation also ended the existing session.
	env.Auth(t, user.Token).Get("/me").Expect(http.StatusUnauthorized)
}

func TestTwoFactorChallengeIsRejectedAfterPasswordReset(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	secret := enableTwoFactor(t, env, user.Token)

	challenge := challengeFor(t, env, user)

	// Tokens and challenges have a precision of a second.
	time.Sleep(1100 * time.Millisecond)
	resetPassword(t, env, user.Email, "a-brand-new-password")

	env.Auth(t, "").Post("/login/2fa", H{"challenge_token": challenge, "code": harness.TOTP(t, secret)}).
		ExpectProblem(http.StatusUnauthorized, "invalid or expired two-factor challenge")

	// 2FA stays enabled after a reset.
	user.Password = "a-brand-new-password"
	fresh := challengeFor(t, env, user)
	env.Auth(t, "").Post("/login/2fa", H{"challenge_token": fresh, "code": harness.TOTP(t, secret)}).Expect(http.StatusOK)
}

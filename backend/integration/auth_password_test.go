package integration

import (
	"backend/integration/harness"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const resetSubject = "Wachtwoord herstellen"

func forgotPassword(t *testing.T, env *harness.Env, email, origin string) {
	t.Helper()
	api := env.Auth(t, "")
	if origin != "" {
		api = api.With("Origin", origin)
	}
	api.Post("/password/forgot", H{"email": email}).Expect(http.StatusNoContent)
}

func submitReset(t *testing.T, env *harness.Env, token, password, confirmation string) *harness.Response {
	t.Helper()
	return env.Auth(t, "").Post("/password/reset", H{"token": token, "password": password, "password_confirmation": confirmation})
}

// resetPassword runs the whole email flow for a user that hasn't asked for a reset in
// the last minute.
func resetPassword(t *testing.T, env *harness.Env, email, password string) {
	t.Helper()
	before := env.Mail.Count(t, email, resetSubject)
	forgotPassword(t, env, email, "")
	token := env.Mail.WaitFor(t, email, resetSubject, before+1, 30*time.Second).Token(t)
	submitReset(t, env, token, password, password).Expect(http.StatusNoContent)
}

func TestPasswordResetHappyPath(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithFirstName("Paula"), harness.WithPermissions(map[string]string{"MODULES": "READ"}))
	other := env.Login(t, user.Email, user.Password)

	// Warm the session caches of every service.
	env.Auth(t, user.Token).Get("/me").Expect(http.StatusOK)
	env.CMS(t, user.Token).Get("/modules").Expect(http.StatusOK)
	env.Courses(t, other).Get("/modules").Expect(http.StatusOK)

	forgotPassword(t, env, strings.ToUpper(user.Email), harness.Origin)
	mail := env.Mail.WaitForOne(t, user.Email, resetSubject)
	token := mail.Token(t)
	link, err := url.Parse(mail.Link())
	if err != nil || link.Host != "localhost" || link.Path != "/reset-password" || link.Query().Get("token") != token {
		t.Fatalf("expected a link to %s/reset-password with the token, got %q", harness.Origin, mail.Link())
	}
	if !strings.Contains(mail.Text, "Beste Paula") {
		t.Fatalf("the email greets the user by first name:\n%s", mail.Text)
	}

	// Tokens and the password change have a precision of a second.
	time.Sleep(1100 * time.Millisecond)
	submitReset(t, env, token, "new-password-123", "new-password-123").Expect(http.StatusNoContent)

	env.Auth(t, "").Post("/login", H{"email": user.Email, "password": user.Password}).Expect(http.StatusUnauthorized)
	newToken := env.Login(t, user.Email, "new-password-123")

	// Every session from before the reset is logged out, in every service.
	env.Auth(t, user.Token).Get("/me").Expect(http.StatusUnauthorized)
	env.CMS(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)
	env.Courses(t, other).Get("/modules").Expect(http.StatusUnauthorized)
	env.Auth(t, newToken).Get("/me").Expect(http.StatusOK)

	// The token can be used once.
	submitReset(t, env, token, "another-password", "another-password").ExpectProblem(http.StatusUnauthorized, "invalid or expired password reset token")

	var used, queued, sent bool
	env.QueryRow(t, "SELECT used_at IS NOT NULL, queued_at IS NOT NULL, sent_at IS NOT NULL FROM password_resets WHERE user_uuid = $1",
		[]any{user.UUID}, &used, &queued, &sent)
	if !used || !queued || !sent {
		t.Fatalf("the reset must be queued, sent and used: %v %v %v", queued, sent, used)
	}
}

func TestPasswordResetSetsFirstPasswordOfCMSUser(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutPassword())

	resetPassword(t, env, user.Email, "first-password")
	env.Login(t, user.Email, "first-password")
}

func TestPasswordResetRejections(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	forgotPassword(t, env, user.Email, "https://evil.example")
	mail := env.Mail.WaitForOne(t, user.Email, resetSubject)
	if mail.Link() != "" {
		t.Fatalf("a request from an unknown origin must not get a link: %q", mail.Link())
	}
	token := mail.Token(t)

	submitReset(t, env, token, "password-one", "password-two").ExpectProblem(http.StatusUnprocessableEntity, "password and password confirmation do not match")
	submitReset(t, env, token, "short", "short").Expect(http.StatusUnprocessableEntity)
	submitReset(t, env, "", "long-enough", "long-enough").Expect(http.StatusUnprocessableEntity)
	submitReset(t, env, strings.Repeat("A", 256), "long-enough", "long-enough").Expect(http.StatusUnprocessableEntity)
	submitReset(t, env, "BBBBBBBBBBBBBBBBBBBBBBBBBB", "long-enough", "long-enough").Expect(http.StatusUnauthorized)

	// None of that used the token up, but expiry does.
	env.Exec(t, "UPDATE password_resets SET expires_at = now() - interval '1 second' WHERE user_uuid = $1", user.UUID)
	submitReset(t, env, token, "long-enough", "long-enough").Expect(http.StatusUnauthorized)
	env.Login(t, user.Email, user.Password)
}

func TestPasswordResetInvalidatesOtherResets(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	forgotPassword(t, env, user.Email, "")
	first := env.Mail.WaitForOne(t, user.Email, resetSubject).Token(t)

	env.Exec(t, "UPDATE password_resets SET created_at = created_at - interval '2 minutes' WHERE user_uuid = $1", user.UUID)
	forgotPassword(t, env, user.Email, "")
	second := env.Mail.WaitFor(t, user.Email, resetSubject, 2, 30*time.Second).Token(t)
	if first == second {
		t.Fatal("every reset gets its own token")
	}

	// Both work until one is used.
	submitReset(t, env, first, "first-wins", "first-wins").Expect(http.StatusNoContent)
	submitReset(t, env, second, "second-loses", "second-loses").Expect(http.StatusUnauthorized)
	env.Login(t, user.Email, "first-wins")
}

func TestForgotPasswordDoesNotRevealAccounts(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	active := env.NewUser(t, company, harness.WithoutLogin())
	inactive := env.NewUser(t, company, harness.WithStatus("INACTIVE"), harness.WithoutLogin())
	unknown := company.Email("nobody")

	for _, email := range []string{active.Email, inactive.Email, unknown} {
		forgotPassword(t, env, email, "")
	}
	// Within the cooldown of a minute a second request sends nothing.
	forgotPassword(t, env, active.Email, "")

	env.Mail.WaitForOne(t, active.Email, resetSubject)
	env.Mail.ExpectCount(t, active.Email, resetSubject, 1, 3*time.Second)
	env.Mail.ExpectCount(t, inactive.Email, resetSubject, 0, 0)
	env.Mail.ExpectCount(t, unknown, resetSubject, 0, 0)
	if n := env.Count(t, "SELECT count(*) FROM password_resets WHERE user_uuid = $1", inactive.UUID); n != 0 {
		t.Fatalf("no reset may be created for an inactive user, got %d", n)
	}

	env.Auth(t, "").Post("/password/forgot", H{"email": "not-an-email"}).Expect(http.StatusUnprocessableEntity)
}

package integration

import (
	"backend/integration/harness"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const verificationSubject = "E-mailadres bevestigen"

type H = harness.Object

func register(t *testing.T, env *harness.Env, email, origin string) *harness.Response {
	t.Helper()
	api := env.Auth(t, "")
	if origin != "" {
		api = api.With("Origin", origin)
	}
	return api.Post("/register", H{"email": email, "name_first": "Reggie", "name_last": "Strant"})
}

func verifyEmail(t *testing.T, env *harness.Env, token, password, confirmation string) *harness.Response {
	t.Helper()
	return env.Auth(t, "").Post("/email/verify", H{"token": token, "password": password, "password_confirmation": confirmation})
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func TestRegistrationHappyPath(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	// A default role is assigned once the address is verified, not at registration.
	defaultRole := harness.Create(t, env.AdminAuth(t), "/companies/"+company.UUID+"/roles", H{
		"name":        harness.Unique("default"),
		"is_default":  true,
		"permissions": []H{{"resource": "MODULES", "access": "READ"}},
	})

	email := company.Email("new")
	user := register(t, env, email, "").Expect(http.StatusCreated).Object()

	if user.Str("email") != email || user.Str("company_uuid") != company.UUID {
		t.Fatalf("unexpected user: %v", user)
	}
	if user.Str("status") != "ONBOARDING" || !user.IsNull("email_verified_at") || user.Bool("totp_enabled") {
		t.Fatalf("a registered user must be onboarding and unverified: %v", user)
	}
	for _, secret := range []string{"password_hash", "password", "totp_secret", "password_changed_at"} {
		if user.Has(secret) {
			t.Fatalf("response leaks %s: %v", secret, user)
		}
	}
	roles := env.AdminAuth(t).Get("/companies/" + company.UUID + "/users/" + user.Str("uuid") + "/roles").Expect(http.StatusOK).Objects()
	if len(roles) != 0 {
		t.Fatalf("an unverified user must not have roles yet: %v", roles)
	}

	mail := env.Mail.WaitForOne(t, email, verificationSubject)
	token := mail.Token(t)
	if mail.Link() != "" {
		t.Fatalf("a registration without an allowed origin must not contain a link:\n%s", mail.Text)
	}
	if !strings.Contains(mail.Text, "Beste Reggie") {
		t.Fatalf("the email should greet the user by first name:\n%s", mail.Text)
	}

	// Only the hash of the token is stored, and the row is marked as queued and sent.
	var hash string
	var queued, sent bool
	env.QueryRow(t, "SELECT token_hash, queued_at IS NOT NULL, sent_at IS NOT NULL FROM email_verifications WHERE user_uuid = $1",
		[]any{user.Str("uuid")}, &hash, &queued, &sent)
	if hash != sha256Hex(token) || !queued || !sent {
		t.Fatalf("stored verification: hash matches %v, queued %v, sent %v", hash == sha256Hex(token), queued, sent)
	}

	// There is no password before the verification.
	env.Auth(t, "").Post("/login", H{"email": email, "password": "anything-at-all"}).ExpectProblem(http.StatusUnauthorized, "invalid email or password")

	verifyEmail(t, env, token, "chosen-password", "chosen-password").Expect(http.StatusNoContent)

	userToken := env.Login(t, email, "chosen-password")
	me := env.Auth(t, userToken).Get("/me").Expect(http.StatusOK).Object()
	if me.IsNull("email_verified_at") {
		t.Fatalf("email_verified_at must be set after verification: %v", me)
	}
	if harness.Find(me.List("permissions"), "resource", "MODULES") == nil {
		t.Fatalf("the default role %s must be assigned after verification: %v", defaultRole.Str("uuid"), me.List("permissions"))
	}
}

func TestRegistrationEmailLinksOnlyToAllowedOrigins(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	allowed := company.Email("allowed")
	register(t, env, allowed, harness.Origin).Expect(http.StatusCreated)
	mail := env.Mail.WaitForOne(t, allowed, verificationSubject)
	link, err := url.Parse(mail.Link())
	if err != nil || link.Scheme+"://"+link.Host != harness.Origin || link.Path != "/verify-email" {
		t.Fatalf("expected a link to %s/verify-email, got %q", harness.Origin, mail.Link())
	}
	if link.Query().Get("token") != mail.Token(t) {
		t.Fatalf("the link must carry the same token as the code in the email:\n%s", mail.Text)
	}

	for _, origin := range []string{"https://evil.example", harness.Origin + "/", "http://localhost", "https://localhost.evil.example"} {
		email := company.Email("disallowed")
		register(t, env, email, origin).Expect(http.StatusCreated)
		mail := env.Mail.WaitForOne(t, email, verificationSubject)
		if mail.Link() != "" {
			t.Fatalf("origin %q is not allowed, yet the email links to %q", origin, mail.Link())
		}
		mail.Token(t)
	}
}

func TestRegistrationNormalizesEmail(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	local := harness.Unique("Mixed")
	user := register(t, env, strings.ToUpper(local)+"@"+strings.ToUpper(company.Domain), "").Expect(http.StatusCreated).Object()
	if want := strings.ToLower(local) + "@" + company.Domain; user.Str("email") != want {
		t.Fatalf("expected the email to be stored as %q, got %q", want, user.Str("email"))
	}

	// The same address in another case is the same account.
	register(t, env, strings.ToLower(local)+"@"+company.Domain, "").ExpectProblem(http.StatusConflict, "already exists")
}

func TestRegistrationRejections(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	existing := company.Email("taken")
	register(t, env, existing, "").Expect(http.StatusCreated)
	// Also before the first registration is verified.
	register(t, env, existing, "").ExpectProblem(http.StatusConflict, "an account with this email already exists")

	cmsUser := env.NewUser(t, company, harness.WithoutPassword())
	register(t, env, cmsUser.Email, "").Expect(http.StatusConflict)

	register(t, env, harness.Unique("x")+"@unknown-"+harness.Unique("domain")+".test", "").
		ExpectProblem(http.StatusUnprocessableEntity, "no company is registered for this email domain")
	register(t, env, harness.Unique("x")+"@sub."+company.Domain, "").
		ExpectProblem(http.StatusUnprocessableEntity, "no company is registered")

	for name, body := range map[string]H{
		"invalid email":  {"email": "not-an-email"},
		"missing email":  {"name_first": "No"},
		"email too long": {"email": strings.Repeat("a", 250) + "@" + company.Domain},
		"name too long":  {"email": company.Email("long"), "name_first": strings.Repeat("n", 256)},
		"unknown field":  {"email": company.Email("field"), "password": "set-it-now"},
		"wrong type":     {"email": 42},
	} {
		t.Run(name, func(t *testing.T) {
			env.Auth(t, "").Post("/register", body).Expect(http.StatusUnprocessableEntity)
		})
	}

	// A deleted company no longer accepts registrations.
	gone := env.NewCompany(t)
	env.AdminCMS(t).Delete("/companies/" + gone.UUID).Expect(http.StatusNoContent)
	register(t, env, gone.Email("late"), "").ExpectProblem(http.StatusUnprocessableEntity, "no company is registered")
}

func TestEmailVerificationRejections(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	email := company.Email("verify")
	user := register(t, env, email, "").Expect(http.StatusCreated).Object()
	token := env.Mail.WaitForOne(t, email, verificationSubject).Token(t)

	verifyEmail(t, env, token, "password-one", "password-two").
		ExpectProblem(http.StatusUnprocessableEntity, "password and password confirmation do not match")
	verifyEmail(t, env, token, "short", "short").Expect(http.StatusUnprocessableEntity)
	verifyEmail(t, env, token, strings.Repeat("p", 129), strings.Repeat("p", 129)).Expect(http.StatusUnprocessableEntity)
	verifyEmail(t, env, "", "long-enough", "long-enough").Expect(http.StatusUnprocessableEntity)
	verifyEmail(t, env, "AAAAAAAAAAAAAAAAAAAAAAAAAA", "long-enough", "long-enough").
		ExpectProblem(http.StatusUnauthorized, "invalid or expired email verification token")
	verifyEmail(t, env, strings.ToLower(token), "long-enough", "long-enough").Expect(http.StatusUnauthorized)

	// The rejected attempts didn't use the token up.
	verifyEmail(t, env, token, "long-enough", "long-enough").Expect(http.StatusNoContent)
	verifyEmail(t, env, token, "another-password", "another-password").Expect(http.StatusUnauthorized)
	env.Login(t, email, "long-enough")

	// An expired token.
	expiring := company.Email("expiring")
	expiringUser := register(t, env, expiring, "").Expect(http.StatusCreated).Object()
	expiredToken := env.Mail.WaitForOne(t, expiring, verificationSubject).Token(t)
	env.Exec(t, "UPDATE email_verifications SET expires_at = now() - interval '1 second' WHERE user_uuid = $1", expiringUser.Str("uuid"))
	verifyEmail(t, env, expiredToken, "long-enough", "long-enough").Expect(http.StatusUnauthorized)

	_ = user
}

func TestEmailVerificationResend(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	email := company.Email("resend")
	user := register(t, env, email, "").Expect(http.StatusCreated).Object()
	first := env.Mail.WaitForOne(t, email, verificationSubject).Token(t)

	// Within the cooldown of a minute, nothing is sent, but the answer is the same.
	env.Auth(t, "").Post("/email/resend", H{"email": email}).Expect(http.StatusNoContent)
	env.Mail.ExpectCount(t, email, verificationSubject, 1, 3*time.Second)

	env.Exec(t, "UPDATE email_verifications SET created_at = created_at - interval '2 minutes' WHERE user_uuid = $1", user.Str("uuid"))
	env.Auth(t, "").With("Origin", harness.Origin).Post("/email/resend", H{"email": strings.ToUpper(email)}).Expect(http.StatusNoContent)
	second := env.Mail.WaitFor(t, email, verificationSubject, 2, 30*time.Second)
	if second.Token(t) == first || !strings.Contains(second.Link(), "/verify-email?token=") {
		t.Fatalf("the resent email must have a new token and the link of the allowed origin:\n%s", second.Text)
	}

	// Verifying with one token invalidates every other.
	verifyEmail(t, env, second.Token(t), "long-enough", "long-enough").Expect(http.StatusNoContent)
	verifyEmail(t, env, first, "long-enough", "long-enough").Expect(http.StatusUnauthorized)

	// Verified, unknown and malformed addresses: the same answer, and no email.
	env.Exec(t, "UPDATE email_verifications SET created_at = created_at - interval '2 minutes' WHERE user_uuid = $1", user.Str("uuid"))
	env.Auth(t, "").Post("/email/resend", H{"email": email}).Expect(http.StatusNoContent)
	unknown := company.Email("nobody")
	env.Auth(t, "").Post("/email/resend", H{"email": unknown}).Expect(http.StatusNoContent)
	env.Auth(t, "").Post("/email/resend", H{"email": "not-an-email"}).Expect(http.StatusUnprocessableEntity)
	env.Mail.ExpectCount(t, email, verificationSubject, 2, 3*time.Second)
	env.Mail.ExpectCount(t, unknown, verificationSubject, 0, 0)
}

func TestEmailVerificationOfInactiveUser(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	email := company.Email("inactive")
	user := register(t, env, email, "").Expect(http.StatusCreated).Object()
	token := env.Mail.WaitForOne(t, email, verificationSubject).Token(t)

	env.AdminCMS(t).Put("/users/"+user.Str("uuid"), H{"email": email, "status": "INACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK)

	verifyEmail(t, env, token, "long-enough", "long-enough").ExpectProblem(http.StatusForbidden, "user is inactive")

	env.Exec(t, "UPDATE email_verifications SET created_at = created_at - interval '2 minutes' WHERE user_uuid = $1", user.Str("uuid"))
	env.Auth(t, "").Post("/email/resend", H{"email": email}).Expect(http.StatusNoContent)
	env.Mail.ExpectCount(t, email, verificationSubject, 1, 3*time.Second)
}

func TestLoginOfUnverifiedUser(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	email := company.Email("unverified")
	user := register(t, env, email, "").Expect(http.StatusCreated).Object()
	env.SetPassword(t, user.Str("uuid"))

	// The check runs after the password, so it doesn't reveal which addresses exist.
	env.Auth(t, "").Post("/login", H{"email": email, "password": "wrong-password"}).ExpectProblem(http.StatusUnauthorized, "invalid email or password")
	env.Auth(t, "").Post("/login", H{"email": email, "password": harness.DefaultPassword}).ExpectProblem(http.StatusForbidden, "email address is not verified")
}

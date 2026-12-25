package integration

import (
	"backend/integration/harness"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestLoginHappyPath(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithPermissions(map[string]string{"MODULES": "WRITE", "USERS": "READ"}), harness.WithoutLogin())

	started := time.Now()
	res := env.Auth(t, "").Post("/login", H{"email": user.Email, "password": user.Password}).Expect(http.StatusOK)
	body := res.Object()

	if body.Bool("two_factor_required") || body.Has("challenge_token") {
		t.Fatalf("a user without 2FA gets a token directly: %v", body)
	}
	expires, err := time.Parse(time.RFC3339, body.Str("expires_at"))
	if err != nil || expires.Sub(started) < 23*time.Hour || expires.Sub(started) > 25*time.Hour {
		t.Fatalf("a token lasts 24 hours, expires_at is %q", body.Str("expires_at"))
	}

	// The token is only handed out as an HttpOnly cookie, never in the body.
	if body.Has("token") {
		t.Fatalf("the login response body must not contain the token: %v", body)
	}
	cookie := res.SessionCookie()
	if cookie == nil || cookie.Value == "" {
		t.Fatalf("a login sets the session cookie: %s", res)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "" {
		t.Fatalf("the session cookie is HttpOnly, Secure, SameSite=Strict, Path=/ and host-only: %q", res.Header.Values("Set-Cookie"))
	}
	if !cookie.Expires.Equal(expires.Truncate(time.Second)) || cookie.MaxAge < int((23*time.Hour).Seconds()) {
		t.Fatalf("the session cookie lasts as long as the token (%s): %q", expires, res.Header.Values("Set-Cookie"))
	}

	claims := harness.ParseClaims(t, cookie.Value)
	if claims.Subject != user.UUID || claims.Issuer != "nurse-training-auth" || claims.Purpose != "" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	me := body.Obj("user")
	if me.Str("uuid") != user.UUID || me.Str("email") != user.Email || me.Bool("general_admin") || me.Bool("company_admin") {
		t.Fatalf("unexpected user in the login response: %v", me)
	}
	if me.Has("password_hash") || me.Has("totp_secret") {
		t.Fatalf("the login response leaks secrets: %v", me)
	}
	permissions := me.List("permissions")
	if len(permissions) != 2 ||
		harness.Find(permissions, "resource", "MODULES").Str("access") != "WRITE" ||
		harness.Find(permissions, "resource", "USERS").Str("access") != "READ" {
		t.Fatalf("expected exactly the role's permissions, got %v", permissions)
	}
	if !me.IsNull("branding") {
		t.Fatalf("a company without branding has branding null: %v", me)
	}
}

func TestLoginIsCaseInsensitiveAndDoesNotRevealAccounts(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	env.Login(t, strings.ToUpper(user.Email), user.Password)
	env.Login(t, "  "+user.Email+"  ", user.Password)

	wrongPassword := env.Auth(t, "").Post("/login", H{"email": user.Email, "password": "not-the-password"}).Expect(http.StatusUnauthorized)
	unknownUser := env.Auth(t, "").Post("/login", H{"email": company.Email("ghost"), "password": "not-the-password"}).Expect(http.StatusUnauthorized)
	noPassword := env.NewUser(t, company, harness.WithoutPassword())
	passwordless := env.Auth(t, "").Post("/login", H{"email": noPassword.Email, "password": ""}).Expect(http.StatusUnauthorized)

	if wrongPassword.Detail() != unknownUser.Detail() || unknownUser.Detail() != passwordless.Detail() {
		t.Fatalf("the answers must not tell the cases apart: %q, %q, %q", wrongPassword.Detail(), unknownUser.Detail(), passwordless.Detail())
	}

	env.Auth(t, "").Post("/login", H{"email": user.Email, "password": strings.Repeat("x", 129)}).Expect(http.StatusUnprocessableEntity)
	env.Auth(t, "").Post("/login", H{"email": user.Email}).Expect(http.StatusUnprocessableEntity)
	env.Auth(t, "").Post("/login", harness.RawBody{ContentType: "application/json", Data: []byte(`{"email":`)}).Expect(http.StatusBadRequest)
}

func TestLoginOfInactiveUser(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithStatus("INACTIVE"), harness.WithoutLogin())

	env.Auth(t, "").Post("/login", H{"email": user.Email, "password": user.Password}).ExpectProblem(http.StatusForbidden, "user is inactive")
	env.Auth(t, "").Post("/login", H{"email": user.Email, "password": "wrong-password"}).Expect(http.StatusUnauthorized)

	// Every other status can log in.
	for _, status := range []string{"ONBOARDING", "ONBOARDING_EXTENDED", "ACTIVE"} {
		env.NewUser(t, company, harness.WithStatus(status))
	}
}

func TestTurnstileProtectsPublicEndpoints(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	// Every endpoint that needs a token, with a body that would otherwise be valid.
	protected := map[string]H{
		"/register":               {"email": company.Email("bot")},
		"/login":                  {"email": user.Email, "password": user.Password},
		"/login/2fa":              {"challenge_token": "x", "code": "123456"},
		"/password/forgot":        {"email": user.Email},
		"/password/reset":         {"token": "x", "password": "long-enough", "password_confirmation": "long-enough"},
		"/email/verify":           {"token": "x", "password": "long-enough", "password_confirmation": "long-enough"},
		"/email/resend":           {"email": user.Email},
		"/passkey/login":          nil,
		"/passkey/complete-login": {"challenge_token": "x", "credential": H{}},
	}
	for path, body := range protected {
		t.Run(path, func(t *testing.T) {
			api := env.Auth(t, "")
			api.Without("X-Turnstile-Token").Post(path, body).ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
			api.With("X-Turnstile-Token", strings.Repeat("x", 2049)).Post(path, body).ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
		})
	}

	// Cloudflare's always-failing test key rejects the dummy token.
	reject := env.Raw(t, env.AuthTurnstileRejectURL+"/api/auth").With("X-Turnstile-Token", harness.TurnstileToken)
	reject.Post("/login", H{"email": user.Email, "password": user.Password}).ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
	reject.Post("/password/forgot", H{"email": user.Email}).ExpectProblem(http.StatusBadRequest, "invalid turnstile token")

	// So do the passkey endpoints, also for a logged in user.
	token := env.Login(t, user.Email, user.Password)
	passkeys := env.Auth(t, token).Without("X-Turnstile-Token")
	passkeys.Get("/passkeys").ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
	passkeys.Post("/passkeys/register/begin", H{"password": user.Password, "code": "123456"}).ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
	passkeys.Delete("/passkeys/"+uuid.NewString()).ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
	// Turnstile is checked before authentication.
	env.Auth(t, "").Without("X-Turnstile-Token").Get("/passkeys").ExpectProblem(http.StatusBadRequest, "invalid turnstile token")
	env.Auth(t, token).Get("/passkeys").Expect(http.StatusOK)

	// The other authenticated endpoints don't need a token.
	auth := env.Auth(t, token).Without("X-Turnstile-Token")
	auth.Get("/me").Expect(http.StatusOK)
	auth.Get("/sessions").Expect(http.StatusOK)
	auth.Get("/companies/" + company.UUID + "/roles").Expect(http.StatusForbidden)
	auth.Post("/2fa/setup", nil).Expect(http.StatusOK)
	auth.Post("/logout", nil).Expect(http.StatusNoContent)
}

func TestTurnstileFailsClosedWhileCloudflareIsUnreachable(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	// This instance resolves challenges.cloudflare.com to a closed port. Bot protection
	// must not be skipped, and the documented answer is 503 (docs/resilience.md), from
	// the first request on: not only once the circuit breaker has opened. That's why
	// this instance gets no other traffic, and why the check needs a fresh stack, which
	// run.sh starts.
	offline := env.Raw(t, env.AuthTurnstileOfflineURL+"/api/auth").With("X-Turnstile-Token", harness.TurnstileToken)
	for range 3 {
		offline.Post("/login", H{"email": user.Email, "password": user.Password}).
			ExpectProblem(http.StatusServiceUnavailable, "turnstile verification unavailable")
	}

	// Endpoints without Turnstile keep working.
	token := env.Login(t, user.Email, user.Password)
	env.Raw(t, env.AuthTurnstileOfflineURL+"/api/auth").Token(token).Get("/me").Expect(http.StatusOK)
}

func TestAccessTokenValidation(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.InDepartments(company.DepartmentUUID), harness.WithPermissions(map[string]string{"MODULES": "READ"}))

	valid := harness.ParseClaims(t, user.Token)
	expired := harness.AccessClaims(user.UUID, -time.Minute)
	expired.ID = valid.ID
	wrongIssuer := harness.AccessClaims(user.UUID, time.Hour)
	wrongIssuer.ID = valid.ID
	wrongIssuer.Issuer = "someone-else"
	challenge := valid
	challenge.Purpose = "two_factor"
	otherSubject := valid
	otherSubject.Subject = uuid.NewString()
	noExpiry := valid
	noExpiry.ExpiresAt = nil
	unknownSession := harness.AccessClaims(user.UUID, time.Hour)

	session := func(token string) string { return harness.SessionCookie + "=" + token }
	// Values of the Cookie header.
	rejected := map[string]string{
		"other cookie name":     "session=" + user.Token,
		"empty":                 session(""),
		"garbage":               session("not.a.jwt"),
		"wrong secret":          session(harness.ForgeToken(t, "a-different-secret-that-is-long-enough!", jwt.SigningMethodHS256, valid)),
		"alg none":              session(harness.ForgeToken(t, "", jwt.SigningMethodNone, valid)),
		"other hmac alg":        session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS512, valid)),
		"expired":               session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, expired)),
		"no expiry":             session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, noExpiry)),
		"wrong issuer":          session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, wrongIssuer)),
		"challenge purpose":     session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, challenge)),
		"session of other user": session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, otherSubject)),
		"unknown session":       session(harness.ForgeToken(t, env.JWTSecret, jwt.SigningMethodHS256, unknownSession)),
	}

	services := map[string]harness.API{
		"auth":    env.Auth(t, ""),
		"cms":     env.CMS(t, ""),
		"courses": env.Courses(t, ""),
	}
	paths := map[string]string{"auth": "/me", "cms": "/modules", "courses": "/modules"}

	for service, api := range services {
		api.Get(paths[service]).ExpectProblem(http.StatusUnauthorized, "not authenticated")
		for name, header := range rejected {
			t.Run(service+"/"+name, func(t *testing.T) {
				api.With("Cookie", header).Get(paths[service]).ExpectProblem(http.StatusUnauthorized, "not authenticated")
			})
		}
		// A valid token is no longer accepted as a bearer token.
		api.With("Authorization", "Bearer "+user.Token).Get(paths[service]).ExpectProblem(http.StatusUnauthorized, "not authenticated")
		// One token works in every service.
		api.Token(user.Token).Get(paths[service]).Expect(http.StatusOK)
	}
}

func TestLogout(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithPermissions(map[string]string{"MODULES": "READ"}))

	// Fill every cache that could keep the session alive.
	env.Auth(t, user.Token).Get("/me").Expect(http.StatusOK)
	env.Auth(t, user.Token).Get("/me").Expect(http.StatusOK)
	env.CMS(t, user.Token).Get("/modules").Expect(http.StatusOK)
	env.Courses(t, user.Token).Get("/modules").Expect(http.StatusOK)

	other := env.Login(t, user.Email, user.Password)

	cleared := env.Auth(t, user.Token).Post("/logout", nil).Expect(http.StatusNoContent).SessionCookie()
	if cleared == nil || cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Fatalf("logging out deletes the session cookie, got %v", cleared)
	}

	env.Auth(t, user.Token).Get("/me").Expect(http.StatusUnauthorized)
	env.CMS(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)
	env.Courses(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)
	env.Auth(t, user.Token).Post("/logout", nil).Expect(http.StatusUnauthorized)

	// Other sessions stay logged in.
	env.Auth(t, other).Get("/me").Expect(http.StatusOK)

	var revoked bool
	env.QueryRow(t, "SELECT revoked_at IS NOT NULL FROM tokens WHERE uuid = $1", []any{harness.ParseClaims(t, user.Token).ID}, &revoked)
	if !revoked {
		t.Fatal("logging out must set revoked_at")
	}
}

func TestCrossOriginRequestsCannotUseTheSession(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithPermissions(map[string]string{"MODULES": "WRITE"}))
	auth := env.Auth(t, user.Token)

	// SameSite=Strict already keeps browsers from sending the cookie along with requests from other
	// sites. Behind that, a request a browser marks as coming from another origin may read, but not
	// change anything.
	for name, header := range map[string][2]string{
		"cross-site":                    {"Sec-Fetch-Site", "cross-site"},
		"same-site":                     {"Sec-Fetch-Site", "same-site"},
		"foreign origin, older browser": {"Origin", "https://evil.example"},
	} {
		t.Run(name, func(t *testing.T) {
			auth.With(header[0], header[1]).Post("/logout", nil).ExpectProblem(http.StatusForbidden, "cross-origin request")
			env.CMS(t, user.Token).With(header[0], header[1]).Post("/modules", H{"title": "CSRF"}).
				ExpectProblem(http.StatusForbidden, "cross-origin request")
			auth.With(header[0], header[1]).Get("/me").Expect(http.StatusOK)
		})
	}

	// The session survived, and same-origin requests change things.
	auth.Get("/me").Expect(http.StatusOK)
	auth.With("Origin", env.AuthURL).Post("/2fa/setup", nil).Expect(http.StatusOK)
	auth.With("Sec-Fetch-Site", "same-origin").Post("/logout", nil).Expect(http.StatusNoContent)
	auth.Get("/me").Expect(http.StatusUnauthorized)
}

func TestSessions(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	// Sessions are ordered by created_at, which has a precision of a second.
	time.Sleep(1100 * time.Millisecond)
	other := env.Login(t, user.Email, user.Password)
	time.Sleep(1100 * time.Millisecond)
	third := env.Login(t, user.Email, user.Password)

	sessions := env.Auth(t, user.Token).Get("/sessions").Expect(http.StatusOK).Objects()
	if len(sessions) != 3 {
		t.Fatalf("expected 3 sessions, got %v", sessions)
	}
	if sessions[0].Str("uuid") != harness.ParseClaims(t, third).ID {
		t.Fatalf("sessions are newest first: %v", sessions)
	}
	current := harness.ParseClaims(t, user.Token).ID
	for _, session := range sessions {
		if session.Bool("current") != (session.Str("uuid") == current) {
			t.Fatalf("only the session of this token is current: %v", sessions)
		}
		if session.Str("login_method") != "PASSWORD" || session.Str("user_agent") != harness.UserAgent || session.Str("ip_address") == "" {
			t.Fatalf("a session records the login method, user agent and IP address: %v", session)
		}
		if session.Has("user_uuid") || session.Has("revoked_at") {
			t.Fatalf("unexpected session fields: %v", session)
		}
	}

	// Log out another session.
	otherId := harness.ParseClaims(t, other).ID
	env.Courses(t, other).Get("/modules").Expect(http.StatusOK)
	env.Auth(t, user.Token).Delete("/sessions/" + otherId).Expect(http.StatusNoContent)
	env.Courses(t, other).Get("/modules").Expect(http.StatusUnauthorized)
	env.Auth(t, user.Token).Delete("/sessions/"+otherId).ExpectProblem(http.StatusNotFound, "session not found")
	if got := env.Auth(t, user.Token).Get("/sessions").Expect(http.StatusOK).Objects(); len(got) != 2 {
		t.Fatalf("a revoked session is not listed: %v", got)
	}

	// Sessions of other users are not found and can't be ended.
	stranger := env.NewUser(t, company)
	env.Auth(t, stranger.Token).Delete("/sessions/" + harness.ParseClaims(t, third).ID).Expect(http.StatusNotFound)
	env.Auth(t, third).Get("/me").Expect(http.StatusOK)
	if got := env.Auth(t, stranger.Token).Get("/sessions").Expect(http.StatusOK).Objects(); len(got) != 1 {
		t.Fatalf("users only see their own sessions: %v", got)
	}

	env.Auth(t, user.Token).Delete("/sessions/" + uuid.NewString()).Expect(http.StatusNotFound)
	env.Auth(t, user.Token).Delete("/sessions/not-a-uuid").Expect(http.StatusUnprocessableEntity)

	// Ending the current session logs out this token.
	env.Auth(t, user.Token).Delete("/sessions/" + current).Expect(http.StatusNoContent)
	env.Auth(t, user.Token).Get("/sessions").Expect(http.StatusUnauthorized)
}

func TestSessionRecordsLongUserAgentTruncated(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	agent := strings.Repeat("A", 600)
	token := env.Auth(t, "").With("User-Agent", agent).Post("/login", H{"email": user.Email, "password": user.Password}).
		Expect(http.StatusOK).SessionToken()
	session := env.Auth(t, token).Get("/sessions").Expect(http.StatusOK).Objects()[0]
	if len(session.Str("user_agent")) != 512 {
		t.Fatalf("the user agent is stored truncated to 512 characters, got %d", len(session.Str("user_agent")))
	}
}

func TestMe(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	// Every CMS resource, the read-only audit logs, and the roles managed by auth.
	resources := len(cmsResources) + 2

	admin := env.AdminAuth(t).Get("/me").Expect(http.StatusOK).Object()
	if !admin.Bool("general_admin") || len(admin.List("permissions")) != resources {
		t.Fatalf("the general admin has write access to all %d resources: %v", resources, admin)
	}
	for _, permission := range admin.List("permissions") {
		if permission.Str("access") != "WRITE" {
			t.Fatalf("expected write access, got %v", permission)
		}
	}

	companyAdmin := env.NewUser(t, company, harness.AsCompanyAdmin())
	me := env.Auth(t, companyAdmin.Token).Get("/me").Expect(http.StatusOK).Object()
	if !me.Bool("company_admin") || me.Has("general_admin") || len(me.List("permissions")) != resources {
		t.Fatalf("a company admin has every permission in their company: %v", me)
	}

	nobody := env.NewUser(t, company)
	me = env.Auth(t, nobody.Token).Get("/me").Expect(http.StatusOK).Object()
	if me.Has("company_admin") || me.Has("general_admin") || len(me.List("permissions")) != 0 || me.Str("uuid") != nobody.UUID {
		t.Fatalf("a user without roles has no permissions: %v", me)
	}

	// Several roles merge into the highest access per resource.
	merged := env.NewUser(t, company, harness.WithPermissions(map[string]string{"CASES": "READ", "TERMS": "WRITE"}))
	env.AssignRole(t, company.UUID, merged.UUID, env.NewRole(t, env.AdminAuth(t), company.UUID, map[string]string{"CASES": "WRITE"}))
	permissions := env.Auth(t, merged.Token).Get("/me").Expect(http.StatusOK).Object().List("permissions")
	if len(permissions) != 2 || harness.Find(permissions, "resource", "CASES").Str("access") != "WRITE" {
		t.Fatalf("expected CASES WRITE and TERMS WRITE, got %v", permissions)
	}
}

func TestMeIsCachedAndInvalidated(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	auth := env.Auth(t, user.Token)

	if got := auth.Get("/me").Expect(http.StatusOK).Header.Get("X-Cache"); got != "MISS" {
		t.Fatalf("expected the first /me to miss the cache, got %q", got)
	}
	if got := auth.Get("/me").Expect(http.StatusOK).Header.Get("X-Cache"); got != "HIT" {
		t.Fatalf("expected the second /me to hit the cache, got %q", got)
	}

	// A role assigned by someone else shows up at once.
	env.AssignRole(t, company.UUID, user.UUID, env.NewRole(t, env.AdminAuth(t), company.UUID, map[string]string{"THEORIES": "READ"}))
	res := auth.Get("/me").Expect(http.StatusOK)
	if res.Header.Get("X-Cache") == "HIT" || len(res.Object().List("permissions")) != 1 {
		t.Fatalf("a new role must invalidate the cached /me: %s %v", res.Header.Get("X-Cache"), res)
	}

	// So does a change to the user in the CMS.
	env.AdminCMS(t).Put("/users/"+user.UUID, H{"email": user.Email, "status": "ACTIVE", "company_uuid": company.UUID, "name_first": "Renamed"}).Expect(http.StatusOK)
	if got := auth.Get("/me").Expect(http.StatusOK).Object().Str("name_first"); got != "Renamed" {
		t.Fatalf("expected the new name, got %q", got)
	}

	// Another user's cache entry is separate.
	other := env.NewUser(t, company)
	if got := env.Auth(t, other.Token).Get("/me").Expect(http.StatusOK).Object().Str("uuid"); got != other.UUID {
		t.Fatalf("the cache must be per user, got %s", got)
	}
}

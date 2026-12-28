package httpapi

import (
	"backend/shared/audit"
	"backend/shared/authtoken"
	"backend/shared/cache"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

const SessionSecurityScheme = "session"

const SessionCookie = "__Host-session"

var crossOrigin = http.NewCrossOriginProtection()

func NewSessionCookie(token string, expires time.Time) http.Cookie {
	return http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires.UTC(),
		MaxAge:   int(time.Until(expires).Seconds()),
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

func ExpiredSessionCookie() http.Cookie {
	return http.Cookie{
		Name:     SessionCookie,
		Path:     "/",
		MaxAge:   -1,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

type authKey struct{}

// RequireAuth how to protect your api with this middleware
//
//	protected := huma.NewGroup(api)
//	httpapi.RequireAuth(protected, tokens)
//	huma.Register(protected, ...)
func RequireAuth(group *huma.Group, tokens *authtoken.Manager) {
	group.UseMiddleware(AuthMiddleware(group, tokens))
	countGate(group)
	group.UseSimpleModifier(func(op *huma.Operation) {
		op.Security = []map[string][]string{{SessionSecurityScheme: {}}}
		op.Errors = append(op.Errors, http.StatusUnauthorized)
		if op.Method != http.MethodGet && op.Method != http.MethodHead {
			op.Errors = append(op.Errors, http.StatusForbidden)
		}
	})
}

func AuthMiddleware(api huma.API, tokens *authtoken.Manager) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		cookie, err := huma.ReadCookie(ctx, SessionCookie)
		if err != nil || cookie.Value == "" {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}
		token := cookie.Value

		if err := crossOrigin.Check(fetchMetadata(ctx)); err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "cross-origin request")
			return
		}

		auth, err := tokens.Authenticate(ctx.Context(), token)
		switch {
		case err == nil:
			cache.Changed(ctx.Context(), cache.User(auth.User.UUID))
			attributed := huma.WithContext(ctx, audit.WithActor(ctx.Context(), auth.User))
			passGate(huma.WithValue(attributed, authKey{}, auth), next)
		case errors.Is(err, authtoken.ErrInvalidToken),
			errors.Is(err, authtoken.ErrRevokedToken),
			errors.Is(err, authtoken.ErrInactiveUser),
			errors.Is(err, gorm.ErrRecordNotFound):
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "not authenticated")
		default:
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal server error")
		}
	}
}

func fetchMetadata(ctx huma.Context) *http.Request {
	header := http.Header{}
	for _, name := range []string{"Sec-Fetch-Site", "Origin"} {
		if value := ctx.Header(name); value != "" {
			header.Set(name, value)
		}
	}
	return &http.Request{Method: ctx.Method(), Host: ctx.Host(), Header: header}
}

func CurrentAuth(ctx context.Context) (authtoken.Auth, bool) {
	auth, ok := ctx.Value(authKey{}).(authtoken.Auth)
	return auth, ok
}

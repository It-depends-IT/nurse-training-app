package httpapi

import (
	"backend/shared/authtoken"
	"backend/shared/cache"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

const BearerSecurityScheme = "bearer"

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
		op.Security = []map[string][]string{{BearerSecurityScheme: {}}}
		op.Errors = append(op.Errors, http.StatusUnauthorized)
	})
}

func AuthMiddleware(api huma.API, tokens *authtoken.Manager) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		token = strings.TrimSpace(token)
		if !ok || token == "" {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}

		auth, err := tokens.Authenticate(ctx.Context(), token)
		switch {
		case err == nil:
			cache.Changed(ctx.Context(), cache.User(auth.User.UUID))
			passGate(huma.WithValue(ctx, authKey{}, auth), next)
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

func CurrentAuth(ctx context.Context) (authtoken.Auth, bool) {
	auth, ok := ctx.Value(authKey{}).(authtoken.Auth)
	return auth, ok
}

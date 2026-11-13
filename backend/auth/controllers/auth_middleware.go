package controllers

import (
	"backend/auth/services"
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type authKey struct{}

// RequireAuth verifies the bearer JWT and stores the authenticated user in the
// request context. Requests without a valid token are rejected with 401.
func RequireAuth(api huma.API, service *services.AuthService) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}

		auth, err := service.Authenticate(strings.TrimSpace(token))
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}

		next(huma.WithValue(ctx, authKey{}, auth))
	}
}

func currentAuth(ctx context.Context) services.Auth {
	return ctx.Value(authKey{}).(services.Auth)
}

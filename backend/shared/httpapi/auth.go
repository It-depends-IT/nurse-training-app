package httpapi

import (
	"backend/shared/authtoken"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

const BearerSecurityScheme = "bearer"

type authKey struct{}

// RequireAuth protects every operation registered on the group afterward: the
// request must carry a valid bearer JWT, and the operation is documented as
// requiring it. Handlers get the user with CurrentAuth.
//
//	protected := huma.NewGroup(api)
//	httpapi.RequireAuth(protected, tokens)
//	huma.Register(protected, ...)
func RequireAuth(group *huma.Group, tokens *authtoken.Manager) {
	group.UseMiddleware(AuthMiddleware(group, tokens))
	group.UseSimpleModifier(func(op *huma.Operation) {
		op.Security = []map[string][]string{{BearerSecurityScheme: {}}}
		op.Errors = append(op.Errors, http.StatusUnauthorized)
	})
}

// AuthMiddleware verifies the bearer JWT and stores the authenticated user in
// the request context. Requests without a valid token are rejected with 401.
func AuthMiddleware(api huma.API, tokens *authtoken.Manager) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		token = strings.TrimSpace(token)
		if !ok || token == "" {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}

		auth, err := tokens.Authenticate(token)
		switch {
		case err == nil:
			next(huma.WithValue(ctx, authKey{}, auth))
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

// CurrentAuth returns the authenticated user of the request. It is only set
// for operations protected by RequireAuth or AuthMiddleware.
func CurrentAuth(ctx context.Context) (authtoken.Auth, bool) {
	auth, ok := ctx.Value(authKey{}).(authtoken.Auth)
	return auth, ok
}

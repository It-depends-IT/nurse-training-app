package httpapi

import (
	"backend/shared/authtoken"
	"backend/shared/models/enums"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func LoadPermissions(group *huma.Group, tokens *authtoken.Manager) {
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		auth, ok := CurrentAuth(ctx.Context())
		if !ok {
			_ = huma.WriteErr(group, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}

		permissions, err := tokens.Permissions(ctx.Context(), auth.User)
		if err != nil {
			_ = huma.WriteErr(group, ctx, http.StatusInternalServerError, "internal server error")
			return
		}
		auth.Permissions = permissions

		next(huma.WithValue(ctx, authKey{}, auth))
	})
}

func RequirePermission(group *huma.Group, resource enums.PermissionResource) {
	requireAuthorization(group, func(ctx huma.Context, auth authtoken.Auth) bool {
		access := enums.PermissionAccessWrite
		if ctx.Method() == http.MethodGet || ctx.Method() == http.MethodHead {
			access = enums.PermissionAccessRead
		}

		return auth.Permissions.Can(auth.User.CompanyUUID, resource, access)
	})
}

func RequireGeneralAdmin(group *huma.Group) {
	requireAuthorization(group, func(_ huma.Context, auth authtoken.Auth) bool {
		return auth.Permissions.GeneralAdmin
	})
}

func requireAuthorization(group *huma.Group, allowed func(huma.Context, authtoken.Auth) bool) {
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		auth, ok := CurrentAuth(ctx.Context())
		if !ok {
			_ = huma.WriteErr(group, ctx, http.StatusUnauthorized, "not authenticated")
			return
		}
		if !allowed(ctx, auth) {
			_ = huma.WriteErr(group, ctx, http.StatusForbidden, "insufficient permissions")
			return
		}

		passGate(ctx, next)
	})
	countGate(group)
	group.UseSimpleModifier(func(op *huma.Operation) {
		op.Errors = append(op.Errors, http.StatusForbidden)
	})
}

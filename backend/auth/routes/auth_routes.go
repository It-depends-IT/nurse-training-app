package routes

import (
	"backend/auth/controllers"
	"backend/auth/repositories"
	"backend/auth/services"
	"backend/shared/authtoken"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

const BearerSecurityScheme = "bearer"

func AuthRoutes(api huma.API, db *gorm.DB, tokens *authtoken.Manager) {
	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo, tokens)
	authController := controllers.NewAuthController(authService)

	public := huma.NewGroup(api)
	public.UseSimpleModifier(huma.OperationTags("Auth"))

	authenticated := huma.NewGroup(api)
	authenticated.UseSimpleModifier(huma.OperationTags("Auth"))
	authenticated.UseMiddleware(controllers.RequireAuth(api, authService))
	authenticated.UseSimpleModifier(func(op *huma.Operation) {
		op.Security = []map[string][]string{{BearerSecurityScheme: {}}}
		op.Errors = append(op.Errors, http.StatusUnauthorized)
	})

	huma.Register(public, huma.Operation{
		OperationID:   "Register",
		Method:        http.MethodPost,
		Path:          "/register",
		Summary:       "Register an account",
		Description:   "Creates a user in the company whose domain matches the email address.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, authController.Register)

	huma.Register(public, huma.Operation{
		OperationID: "Login",
		Method:      http.MethodPost,
		Path:        "/login",
		Summary:     "Log in",
		Description: "When the user has 2FA enabled and no code is given, responds with two_factor_required " +
			"and no token; retry with the TOTP code.",
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, authController.Login)

	huma.Register(authenticated, huma.Operation{
		OperationID:   "Logout",
		Method:        http.MethodPost,
		Path:          "/logout",
		Summary:       "Log out",
		Description:   "Revokes the token, so it is rejected before it expires.",
		DefaultStatus: http.StatusNoContent,
	}, authController.Logout)

	huma.Register(authenticated, huma.Operation{
		OperationID: "Me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Get the current user",
	}, authController.Me)

	huma.Register(authenticated, huma.Operation{
		OperationID: "SetupTwoFactor",
		Method:      http.MethodPost,
		Path:        "/2fa/setup",
		Summary:     "Generate a 2FA secret",
		Description: "Generates a new TOTP secret. 2FA stays disabled until it is confirmed with /2fa/enable.",
		Errors:      []int{http.StatusConflict},
	}, authController.SetupTOTP)

	huma.Register(authenticated, huma.Operation{
		OperationID:   "EnableTwoFactor",
		Method:        http.MethodPost,
		Path:          "/2fa/enable",
		Summary:       "Enable 2FA",
		Description:   "Confirms the secret from /2fa/setup with a code.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, authController.EnableTOTP)

	huma.Register(authenticated, huma.Operation{
		OperationID:   "DisableTwoFactor",
		Method:        http.MethodPost,
		Path:          "/2fa/disable",
		Summary:       "Disable 2FA",
		Description:   "Requires a current code.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, authController.DisableTOTP)
}

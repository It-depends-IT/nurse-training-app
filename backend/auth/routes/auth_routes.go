package routes

import (
	"backend/auth/controllers"
	"backend/auth/repositories"
	"backend/auth/services"
	"backend/shared/authtoken"
	"backend/shared/httpapi"
	"backend/shared/turnstile"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func AuthRoutes(
	api huma.API,
	db *gorm.DB,
	tokens *authtoken.Manager,
	verifier *turnstile.Verifier,
	publisher services.EmailVerificationPublisher,
	allowedOrigins []string,
	brandings *services.BrandingService,
	logger *slog.Logger,
) {
	userRepo := repositories.NewUserRepository(db)
	passkeyRepo := repositories.NewPasskeyRepository(db)
	auditLogRepo := repositories.NewAuditLogRepository(db)
	emailVerificationService := newEmailVerificationService(db, publisher, allowedOrigins, logger)
	authService := services.NewAuthService(userRepo, brandings, passkeyRepo, auditLogRepo, tokens, emailVerificationService)
	authController := controllers.NewAuthController(authService)

	public := huma.NewGroup(api)
	public.UseSimpleModifier(huma.OperationTags("Auth"))
	httpapi.RequireTurnstile(public, verifier)

	authenticated := huma.NewGroup(api)
	authenticated.UseSimpleModifier(huma.OperationTags("Auth"))
	httpapi.RequireAuth(authenticated, tokens)

	withPermissions := huma.NewGroup(api)
	withPermissions.UseSimpleModifier(huma.OperationTags("Auth"))
	httpapi.RequireAuth(withPermissions, tokens)
	httpapi.LoadPermissions(withPermissions, tokens)

	huma.Register(public, huma.Operation{
		OperationID: "Register",
		Method:      http.MethodPost,
		Path:        "/register",
		Summary:     "Register an account",
		Description: "Creates a user in the company whose domain matches the email address and emails them a verification token. " +
			"The user picks their password at /email/verify, and then gets the default roles of their company. " +
			"When the Origin header is one of WEBAUTHN_RP_ORIGINS, the email links to <origin>/verify-email?token=<token>. " +
			"An address can only be registered once: registering it again is 409, also before it is verified. " +
			"A lost email can be sent again with /email/resend.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, authController.Register)

	huma.Register(public, huma.Operation{
		OperationID: "Login",
		Method:      http.MethodPost,
		Path:        "/login",
		Summary:     "Log in",
		Description: "Sets the HttpOnly session cookie that authenticates every other request. " +
			"When the user has 2FA enabled, responds with two_factor_required and a challenge_token " +
			"instead, and sets no cookie; exchange it for the cookie at /login/2fa. Responds 403 when the user is inactive " +
			"or hasn't verified their email address yet.",
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, authController.Login)

	huma.Register(public, huma.Operation{
		OperationID: "LoginTwoFactor",
		Method:      http.MethodPost,
		Path:        "/login/2fa",
		Summary:     "Complete a 2FA login",
		Description: "Exchanges the challenge_token from /login and a TOTP code for the session cookie. " +
			"The challenge token expires after 5 minutes.",
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, authController.LoginTwoFactor)

	huma.Register(authenticated, huma.Operation{
		OperationID:   "Logout",
		Method:        http.MethodPost,
		Path:          "/logout",
		Summary:       "Log out",
		Description:   "Revokes the session, so its cookie is rejected before it expires, and deletes the cookie.",
		DefaultStatus: http.StatusNoContent,
	}, authController.Logout)

	huma.Register(withPermissions, huma.Operation{
		OperationID: "Me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Get the current user",
		Description: "Includes the user's effective permissions, merged from all of their roles.",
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
		Description:   "Requires a current code. Not allowed while the user has passkeys.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, authController.DisableTOTP)
}

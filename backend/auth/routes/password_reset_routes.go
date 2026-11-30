package routes

import (
	"backend/auth/controllers"
	"backend/auth/repositories"
	"backend/auth/services"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func PasswordResetRoutes(
	api huma.API,
	db *gorm.DB,
	publisher services.PasswordResetPublisher,
	allowedOrigins []string,
	logger *slog.Logger,
) {
	passwordResetRepo := repositories.NewPasswordResetRepository(db)
	userRepo := repositories.NewUserRepository(db)
	passwordResetService := services.NewPasswordResetService(passwordResetRepo, userRepo, publisher, allowedOrigins, logger)
	passwordResetController := controllers.NewPasswordResetController(passwordResetService)

	password := huma.NewGroup(api, "/password")
	password.UseSimpleModifier(huma.OperationTags("Password reset"))

	huma.Register(password, huma.Operation{
		OperationID: "ForgotPassword",
		Method:      http.MethodPost,
		Path:        "/forgot",
		Summary:     "Request a password reset email",
		Description: "Emails a password reset token to the account with this email address. The token expires after 1 hour " +
			"and can be used once at /password/reset. When the Origin header is one of WEBAUTHN_RP_ORIGINS, the email also " +
			"links to <origin>/reset-password?token=<token>. Always responds 204, also when no active account has this email " +
			"address, and sends at most one email per account per minute.",
		DefaultStatus: http.StatusNoContent,
	}, passwordResetController.ForgotPassword)

	huma.Register(password, huma.Operation{
		OperationID: "ResetPassword",
		Method:      http.MethodPost,
		Path:        "/reset",
		Summary:     "Reset a password",
		Description: "Sets a new password with the token from the password reset email. " +
			"Invalidates every other reset token of the account. Responds 422 when the password confirmation doesn't match.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusUnprocessableEntity},
	}, passwordResetController.ResetPassword)
}

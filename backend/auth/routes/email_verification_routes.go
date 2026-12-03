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

func EmailVerificationRoutes(
	api huma.API,
	db *gorm.DB,
	publisher services.EmailVerificationPublisher,
	allowedOrigins []string,
	logger *slog.Logger,
) {
	emailVerificationService := newEmailVerificationService(db, publisher, allowedOrigins, logger)
	emailVerificationController := controllers.NewEmailVerificationController(emailVerificationService)

	email := huma.NewGroup(api, "/email")
	email.UseSimpleModifier(huma.OperationTags("Email verification"))

	huma.Register(email, huma.Operation{
		OperationID: "VerifyEmail",
		Method:      http.MethodPost,
		Path:        "/verify",
		Summary:     "Verify an email address and set a password",
		Description: "Verifies the email address with the token from the verification email, which /register sends, and sets " +
			"the user's password. The user can log in from then on and gets the default roles of their company. " +
			"Invalidates every other verification token of the account. Responds 403 when the user is inactive " +
			"and 422 when the password confirmation doesn't match.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, emailVerificationController.VerifyEmail)

	huma.Register(email, huma.Operation{
		OperationID: "ResendEmailVerification",
		Method:      http.MethodPost,
		Path:        "/resend",
		Summary:     "Resend the verification email",
		Description: "Emails a new verification token to the account with this email address. The token expires after 24 hours. " +
			"When the Origin header is one of WEBAUTHN_RP_ORIGINS, the email also links to <origin>/verify-email?token=<token>. " +
			"Always responds 204, also when no active, unverified account has this email address, " +
			"and sends at most one email per account per minute.",
		DefaultStatus: http.StatusNoContent,
	}, emailVerificationController.ResendEmailVerification)
}

func newEmailVerificationService(
	db *gorm.DB,
	publisher services.EmailVerificationPublisher,
	allowedOrigins []string,
	logger *slog.Logger,
) *services.EmailVerificationService {
	emailVerificationRepo := repositories.NewEmailVerificationRepository(db)
	userRepo := repositories.NewUserRepository(db)

	return services.NewEmailVerificationService(emailVerificationRepo, userRepo, publisher, allowedOrigins, logger)
}

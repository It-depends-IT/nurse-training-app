package routes

import (
	"backend/auth/controllers"
	"backend/auth/repositories"
	"backend/auth/services"
	"backend/shared/authtoken"
	"backend/shared/httpapi"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"
)

func PasskeyRoutes(api huma.API, db *gorm.DB, tokens *authtoken.Manager, webAuthn *webauthn.WebAuthn) {
	passkeyRepo := repositories.NewPasskeyRepository(db)
	userRepo := repositories.NewUserRepository(db)
	userRoleRepo := repositories.NewUserRoleRepository(db)
	passkeyService := services.NewPasskeyService(passkeyRepo, userRepo, userRoleRepo, tokens, webAuthn)
	passkeyController := controllers.NewPasskeyController(passkeyService)

	public := huma.NewGroup(api)
	public.UseSimpleModifier(huma.OperationTags("Passkeys"))

	passkeys := huma.NewGroup(api, "/passkeys")
	passkeys.UseSimpleModifier(huma.OperationTags("Passkeys"))
	httpapi.RequireAuth(passkeys, tokens)

	huma.Register(public, huma.Operation{
		OperationID: "BeginPasskeyLogin",
		Method:      http.MethodPost,
		Path:        "/passkey/login",
		Summary:     "Start a passkey login",
		Description: "Returns options for navigator.credentials.get() and a challenge_token. " +
			"Send the resulting credential with the challenge_token to /login/passkey/finish.",
	}, passkeyController.BeginPasskeyLogin)

	huma.Register(public, huma.Operation{
		OperationID: "FinishPasskeyLogin",
		Method:      http.MethodPost,
		Path:        "/passkey/complete-login",
		Summary:     "Complete a passkey login",
		Description: "Verifies the passkey and responds with a token. A passkey replaces both the password and 2FA. " +
			"The challenge token expires after 5 minutes and can only be used once.",
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, passkeyController.FinishPasskeyLogin)

	huma.Register(passkeys, huma.Operation{
		OperationID: "GetPasskeys",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the current user's passkeys",
	}, passkeyController.GetPasskeys)

	huma.Register(passkeys, huma.Operation{
		OperationID: "BeginPasskeyRegistration",
		Method:      http.MethodPost,
		Path:        "/register/begin",
		Summary:     "Start adding a passkey",
		Description: "Requires 2FA to be enabled, the current password and a TOTP code. Returns options for " +
			"navigator.credentials.create() and a challenge_token. Send the resulting credential with the " +
			"challenge_token to /passkeys/register/finish.",
		Errors: []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, passkeyController.BeginPasskeyRegistration)

	huma.Register(passkeys, huma.Operation{
		OperationID:   "FinishPasskeyRegistration",
		Method:        http.MethodPost,
		Path:          "/register/finish",
		Summary:       "Complete adding a passkey",
		Description:   "Verifies and stores the passkey. The challenge token expires after 5 minutes and can only be used once.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, passkeyController.FinishPasskeyRegistration)

	huma.Register(passkeys, huma.Operation{
		OperationID:   "DeletePasskey",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a passkey",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, passkeyController.DeletePasskey)
}

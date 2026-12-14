package routes

import (
	"backend/auth/controllers"
	"backend/auth/repositories"
	"backend/auth/services"
	"backend/shared/authtoken"
	"backend/shared/httpapi"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func SessionRoutes(api huma.API, db *gorm.DB, tokens *authtoken.Manager) {
	sessionRepo := repositories.NewSessionRepository(db)
	sessionService := services.NewSessionService(sessionRepo, tokens)
	sessionController := controllers.NewSessionController(sessionService)

	sessions := huma.NewGroup(api, "/sessions")
	sessions.UseSimpleModifier(huma.OperationTags("Sessions"))
	httpapi.RequireAuth(sessions, tokens)

	huma.Register(sessions, huma.Operation{
		OperationID: "GetSessions",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the current user's active sessions",
		Description: "Every access token that hasn't expired or been revoked, newest first, with how the user logged in " +
			"(password or passkey) and the IP address and User-Agent it was logged in from. current marks the " +
			"session of the token used for this request.",
	}, sessionController.GetSessions)

	huma.Register(sessions, huma.Operation{
		OperationID: "DeleteSession",
		Method:      http.MethodDelete,
		Path:        "/{id}",
		Summary:     "Log out a session",
		Description: "Revokes the session's token, so it is rejected by every service. " +
			"Deleting the current session logs out the token used for this request.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, sessionController.DeleteSession)
}

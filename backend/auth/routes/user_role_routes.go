package routes

import (
	"backend/auth/controllers"
	"backend/auth/repositories"
	"backend/auth/services"
	"backend/shared/authtoken"
	"backend/shared/httpapi"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func UserRoleRoutes(api huma.API, db *gorm.DB, tokens *authtoken.Manager, logger *slog.Logger) {
	userRoleRepo := repositories.NewUserRoleRepository(db)
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	userRoleService := services.NewUserRoleService(userRoleRepo, userRepo, roleRepo)
	userRoleController := controllers.NewUserRoleController(userRoleService)

	userRoles := huma.NewGroup(api, "/companies/{companyId}/users/{userId}/roles")
	userRoles.UseSimpleModifier(huma.OperationTags("Roles"))
	httpapi.RequireAuth(userRoles, tokens)
	httpapi.LoadPermissions(userRoles, tokens)
	httpapi.AuditDenials(userRoles, db, logger)

	huma.Register(userRoles, huma.Operation{
		OperationID: "GetUserRoles",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List a user's roles",
		Errors:      []int{http.StatusForbidden, http.StatusNotFound},
	}, userRoleController.GetUserRoles)

	huma.Register(userRoles, huma.Operation{
		OperationID: "PostUserRole",
		Method:      http.MethodPost,
		Path:        "",
		Summary:     "Assign a role to a user",
		Description: "Requires write access to roles in the company. Custom roles can only be assigned by users who have " +
			"all of the role's permissions, the company admin role only by company admins and the general admin role " +
			"only by general admins.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, userRoleController.PostUserRole)

	huma.Register(userRoles, huma.Operation{
		OperationID:   "DeleteUserRole",
		Method:        http.MethodDelete,
		Path:          "/{roleId}",
		Summary:       "Remove a role from a user",
		Description:   "Has the same requirements as assigning the role.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusForbidden, http.StatusNotFound},
	}, userRoleController.DeleteUserRole)
}

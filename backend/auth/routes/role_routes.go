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

func RoleRoutes(api huma.API, db *gorm.DB, tokens *authtoken.Manager, logger *slog.Logger) {
	roleRepo := repositories.NewRoleRepository(db)
	roleService := services.NewRoleService(roleRepo)
	roleController := controllers.NewRoleController(roleService)

	roles := huma.NewGroup(api, "/companies/{companyId}/roles")
	roles.UseSimpleModifier(huma.OperationTags("Roles"))
	httpapi.RequireAuth(roles, tokens)
	httpapi.LoadPermissions(roles, tokens)
	httpapi.AuditDenials(roles, db, logger)

	huma.Register(roles, huma.Operation{
		OperationID: "GetRoles",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List roles",
		Description: "Lists the company's custom roles and the built-in roles. Requires read access to roles in the company.",
		Errors:      []int{http.StatusForbidden},
	}, roleController.GetRoles)

	huma.Register(roles, huma.Operation{
		OperationID: "GetRole",
		Method:      http.MethodGet,
		Path:        "/{roleId}",
		Summary:     "Get a role",
		Errors:      []int{http.StatusForbidden, http.StatusNotFound},
	}, roleController.GetRole)

	huma.Register(roles, huma.Operation{
		OperationID: "PostRole",
		Method:      http.MethodPost,
		Path:        "",
		Summary:     "Create a role",
		Description: "Creates a custom role in the company. Requires write access to roles in the company, " +
			"and only permissions the current user has themselves can be granted.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, roleController.PostRole)

	huma.Register(roles, huma.Operation{
		OperationID: "UpdateRole",
		Method:      http.MethodPut,
		Path:        "/{roleId}",
		Summary:     "Replace a role",
		Description: "Replaces a custom role and its permissions. Built-in roles cannot be changed.",
		Errors:      []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, roleController.UpdateRole)

	huma.Register(roles, huma.Operation{
		OperationID:   "DeleteRole",
		Method:        http.MethodDelete,
		Path:          "/{roleId}",
		Summary:       "Delete a role",
		Description:   "Deletes a custom role and removes it from every user. Built-in roles cannot be deleted.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusForbidden, http.StatusNotFound},
	}, roleController.DeleteRole)
}

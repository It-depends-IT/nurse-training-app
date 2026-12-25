package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"
	"backend/shared/httpapi"
	"backend/shared/models/enums"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func AuditLogRoutes(api huma.API, db *gorm.DB) {
	auditLogRepo := repositories.NewAuditLogRepository(db)
	auditLogService := services.NewAuditLogService(auditLogRepo)
	auditLogController := controllers.NewAuditLogController(auditLogService)

	auditLogs := huma.NewGroup(api, "/audit-logs")
	auditLogs.UseSimpleModifier(huma.OperationTags("Audit logs"))
	httpapi.RequirePermission(auditLogs, enums.PermissionResourceAuditLogs)

	huma.Register(auditLogs, huma.Operation{
		OperationID: "GetAuditLogs",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List audit logs",
		Description: "Who changed what, and logins and denied requests, newest first. Only entries about the user's own company " +
			"are listed; general admins see all of them. Returns at most limit entries: pass the uuid of the last one as before to get the next page.",
	}, auditLogController.GetAuditLogs)

	huma.Register(auditLogs, huma.Operation{
		OperationID: "GetAuditLog",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get an audit log",
		Errors:      []int{http.StatusNotFound},
	}, auditLogController.GetAuditLog)
}

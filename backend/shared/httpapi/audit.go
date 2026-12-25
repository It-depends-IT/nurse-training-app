package httpapi

import (
	"backend/shared/audit"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

const auditTimeout = 5 * time.Second

func AuditDenials(group *huma.Group, db *gorm.DB, logger *slog.Logger) {
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(ctx)

		if ctx.Status() != http.StatusForbidden {
			return
		}
		auth, ok := CurrentAuth(ctx.Context())
		if !ok {
			return
		}

		recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx.Context()), auditTimeout)
		defer cancel()

		url := ctx.URL()
		details, err := json.Marshal(map[string]string{"method": ctx.Method(), "path": url.Path})
		if err == nil {
			err = audit.Record(db.WithContext(recordCtx), models.AuditLog{
				Action:      enums.AuditActionAccessDenied,
				CompanyUUID: &auth.User.CompanyUUID,
				Changes:     details,
			})
		}
		if err != nil {
			logger.Error("failed to record denied request",
				"error", err, "operation", ctx.Operation().OperationID, "user_uuid", auth.User.UUID)
		}
	})
}

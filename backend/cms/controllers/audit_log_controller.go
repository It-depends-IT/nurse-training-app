package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"
)

type AuditLogController struct {
	Service *services.AuditLogService
}

func NewAuditLogController(service *services.AuditLogService) *AuditLogController {
	return &AuditLogController{
		Service: service,
	}
}

func (ctrl *AuditLogController) GetAuditLogs(ctx context.Context, in *dto.GetAuditLogsParams) (*Output[[]models.AuditLog], error) {
	logs, err := ctrl.Service.GetAuditLogs(permissions(ctx), in)
	if err != nil {
		return nil, dbError(err, "audit log")
	}

	return output(logs), nil
}

func (ctrl *AuditLogController) GetAuditLog(ctx context.Context, in *IDInput) (*Output[models.AuditLog], error) {
	log, err := ctrl.Service.GetAuditLog(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "audit log")
	}

	return output(log), nil
}

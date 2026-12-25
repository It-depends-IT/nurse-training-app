package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
)

type AuditLogService struct {
	Repo *repositories.AuditLogRepository
}

func NewAuditLogService(repo *repositories.AuditLogRepository) *AuditLogService {
	return &AuditLogService{
		Repo: repo,
	}
}

func (s *AuditLogService) GetAuditLogs(permissions rbac.Permissions, params *dto.GetAuditLogsParams) ([]models.AuditLog, error) {
	return s.Repo.GetAuditLogs(permissions, params)
}

func (s *AuditLogService) GetAuditLog(permissions rbac.Permissions, id uuid.UUID) (models.AuditLog, error) {
	return s.Repo.GetAuditLog(permissions, id)
}

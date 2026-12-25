package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditLogRepository struct {
	DB *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{
		DB: db,
	}
}

func (repo *AuditLogRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "company_uuid", companyUUIDs)
}

func (repo *AuditLogRepository) GetAuditLogs(permissions rbac.Permissions, params *dto.GetAuditLogsParams) ([]models.AuditLog, error) {
	logs := []models.AuditLog{}

	query := repo.scoped(permissions)
	query = filterUUID(query, "company_uuid", params.CompanyUUID)
	query = filterUUID(query, "actor_uuid", params.ActorUUID)
	query = filterUUID(query, "request_uuid", params.RequestUUID)
	if params.Action != "" {
		query = query.Where("action = ?", params.Action)
	}
	if params.Resource != "" {
		query = query.Where("resource = ?", params.Resource)
	}
	if params.ResourceID != "" {
		query = query.Where("resource_id = ?", params.ResourceID)
	}
	if !params.From.IsZero() {
		query = query.Where("created_at >= ?", params.From)
	}
	if !params.To.IsZero() {
		query = query.Where("created_at < ?", params.To)
	}
	if params.Before != uuid.Nil {
		query = query.Where("(created_at, uuid) < (?)", newDB(repo.DB).Model(&models.AuditLog{}).
			Select("created_at", "uuid").
			Where("uuid = ?", params.Before))
	}

	err := query.Order("created_at DESC").Order("uuid DESC").Limit(params.Limit).Find(&logs).Error

	return logs, err
}

func (repo *AuditLogRepository) GetAuditLog(permissions rbac.Permissions, id uuid.UUID) (models.AuditLog, error) {
	var log models.AuditLog

	err := repo.scoped(permissions).First(&log, "uuid = ?", id).Error

	return log, err
}

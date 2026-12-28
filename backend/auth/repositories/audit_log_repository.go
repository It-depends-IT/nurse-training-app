package repositories

import (
	"backend/shared/audit"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"encoding/json"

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

func (repo *AuditLogRepository) CreateLoginFailure(ctx context.Context, user *models.User, email string, reason string) error {
	details := map[string]string{"reason": reason}
	if email != "" {
		details["email"] = email
	}
	changes, err := json.Marshal(details)
	if err != nil {
		return err
	}

	entry := models.AuditLog{Action: enums.AuditActionLoginFailed, Changes: changes}
	if user != nil {
		resource, id := user.TableName(), user.UUID.String()
		entry.Resource, entry.ResourceID, entry.CompanyUUID = &resource, &id, &user.CompanyUUID
	}
	return audit.Record(repo.DB.WithContext(ctx), entry)
}

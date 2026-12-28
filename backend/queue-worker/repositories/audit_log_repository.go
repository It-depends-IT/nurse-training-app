package repositories

import (
	"backend/shared/audit"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuditLogRepository struct {
	DB *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{
		DB: db,
	}
}

func (repo *AuditLogRepository) PruneAuditLogs(ctx context.Context, retentionMonths int, limit int) (int64, error) {
	if retentionMonths < audit.MinRetentionMonths {
		return 0, fmt.Errorf("audit logs must be kept for at least %d month, not %d", audit.MinRetentionMonths, retentionMonths)
	}

	var deleted int64
	err := repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT set_config('audit.prune', 'on', true)").Error; err != nil {
			return err
		}

		expired := tx.Model(&models.AuditLog{}).
			Select("uuid").
			Where("created_at < now() - make_interval(months => ?)", retentionMonths).
			Order("created_at").
			Limit(limit).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
		res := tx.Where("uuid IN (?)", expired).Delete(&models.AuditLog{})
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		deleted = res.RowsAffected

		details, err := json.Marshal(map[string]int64{"deleted": deleted, "retention_months": int64(retentionMonths)})
		if err != nil {
			return err
		}
		resource := models.AuditLog{}.TableName()
		return audit.Record(tx, models.AuditLog{
			Action:   enums.AuditActionPrune,
			Resource: &resource,
			Changes:  details,
		})
	})
	if err != nil {
		return 0, err
	}

	return deleted, nil
}

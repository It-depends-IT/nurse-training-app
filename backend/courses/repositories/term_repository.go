package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TermRepository struct {
	DB *gorm.DB
}

func NewTermRepository(db *gorm.DB) *TermRepository {
	return &TermRepository{
		DB: db,
	}
}

func (repo *TermRepository) GetTerms(userId uuid.UUID, moduleId uuid.UUID, caseId uuid.UUID) ([]models.Term, error) {
	terms := []models.Term{}

	err := repo.DB.Where("case_uuid = ?", caseId).
		Where("case_uuid IN (?)", userCaseIDs(repo.DB, userId, moduleId)).
		Order("term").
		Find(&terms).Error

	return terms, err
}

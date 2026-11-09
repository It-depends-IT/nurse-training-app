package repositories

import (
	"backend/shared/models"

	"gorm.io/gorm"
)

type UserCaseProgressRepository struct {
	DB *gorm.DB
}

func NewUserCaseProgressRepository(db *gorm.DB) *UserCaseProgressRepository {
	return &UserCaseProgressRepository{
		DB: db,
	}
}

func (repo *UserCaseProgressRepository) GetUserCaseProgress() ([]models.UserCaseProgress, error) {
	var progresses []models.UserCaseProgress

	err := repo.DB.Find(&progresses).Error

	return progresses, err
}

func (repo *UserCaseProgressRepository) GetUserCaseProgressByID(userID, caseID string) (models.UserCaseProgress, error) {
	var progress models.UserCaseProgress

	err := repo.DB.Where("user_uuid = ? AND case_uuid = ?", userID, caseID).First(&progress).Error

	return progress, err
}

func (repo *UserCaseProgressRepository) CreateUserCaseProgress(progress *models.UserCaseProgress) error {
	return repo.DB.Create(progress).Error
}

func (repo *UserCaseProgressRepository) UpdateUserCaseProgress(progress *models.UserCaseProgress) error {
	return repo.DB.Save(progress).Error
}

func (repo *UserCaseProgressRepository) DeleteUserCaseProgress(userID, caseID string) error {
	return repo.DB.Delete(&models.UserCaseProgress{}, "user_uuid = ? AND case_uuid = ?", userID, caseID).Error
}

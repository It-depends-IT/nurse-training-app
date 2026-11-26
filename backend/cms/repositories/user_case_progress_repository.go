package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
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

func (repo *UserCaseProgressRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "user_uuid", userUUIDs)
}

// checkReferences makes sure the progress only references rows of the user's company.
func (repo *UserCaseProgressRepository) checkReferences(permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	if err := checkInCompany(repo.DB, permissions, userUUIDs, &progress.UserUUID); err != nil {
		return err
	}
	if err := checkInCompany(repo.DB, permissions, caseUUIDs, &progress.CaseUUID); err != nil {
		return err
	}
	return checkInCompany(repo.DB, permissions, questionUUIDs, progress.CurrentQuestionUUID)
}

func (repo *UserCaseProgressRepository) GetUserCaseProgress(permissions rbac.Permissions) ([]models.UserCaseProgress, error) {
	progresses := []models.UserCaseProgress{}

	err := repo.scoped(permissions).Find(&progresses).Error

	return progresses, err
}

func (repo *UserCaseProgressRepository) GetUserCaseProgressByID(permissions rbac.Permissions, userID, caseID uuid.UUID) (models.UserCaseProgress, error) {
	var progress models.UserCaseProgress

	err := repo.scoped(permissions).Where("user_uuid = ? AND case_uuid = ?", userID, caseID).First(&progress).Error

	return progress, err
}

func (repo *UserCaseProgressRepository) CreateUserCaseProgress(permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	if err := repo.checkReferences(permissions, progress); err != nil {
		return err
	}

	return repo.DB.Create(progress).Error
}

func (repo *UserCaseProgressRepository) UpdateUserCaseProgress(permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	if err := repo.checkReferences(permissions, progress); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), progress)
}

func (repo *UserCaseProgressRepository) DeleteUserCaseProgress(permissions rbac.Permissions, userID, caseID uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.UserCaseProgress{}, "user_uuid = ? AND case_uuid = ?", userID, caseID)
}

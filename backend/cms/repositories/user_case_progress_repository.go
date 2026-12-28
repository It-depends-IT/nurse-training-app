package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"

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

func (repo *UserCaseProgressRepository) checkReferences(permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	return checkInCompany(repo.DB, permissions,
		ref(userUUIDs, &progress.UserUUID),
		ref(caseUUIDs, &progress.CaseUUID),
		ref(questionUUIDs, progress.CurrentQuestionUUID),
	)
}

func (repo *UserCaseProgressRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(permissions), permissions,
		related("User", userUUIDs, enums.PermissionResourceUsers),
		related("Case", caseUUIDs, enums.PermissionResourceCases),
		related("CurrentQuestion", questionUUIDs, enums.PermissionResourceQuestions),
	)
}

func (repo *UserCaseProgressRepository) GetUserCaseProgress(permissions rbac.Permissions, params *dto.GetUserCaseProgressParams) ([]models.UserCaseProgress, error) {
	progresses := []models.UserCaseProgress{}

	query := repo.embedded(permissions)
	query = filterUUID(query, "user_uuid", params.UserUUID)
	query = filterUUID(query, "case_uuid", params.CaseUUID)
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	err := query.Find(&progresses).Error

	return progresses, err
}

func (repo *UserCaseProgressRepository) GetUserCaseProgressByID(permissions rbac.Permissions, userID, caseID uuid.UUID) (models.UserCaseProgress, error) {
	var progress models.UserCaseProgress

	err := repo.embedded(permissions).Where("user_uuid = ? AND case_uuid = ?", userID, caseID).First(&progress).Error

	return progress, err
}

func (repo *UserCaseProgressRepository) CurrentQuestionInCase(progress *models.UserCaseProgress) (bool, error) {
	if progress.CurrentQuestionUUID == nil {
		return true, nil
	}

	return questionInCase(repo.DB, *progress.CurrentQuestionUUID, progress.CaseUUID)
}

func (repo *UserCaseProgressRepository) CreateUserCaseProgress(ctx context.Context, permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	if err := repo.checkReferences(permissions, progress); err != nil {
		return err
	}

	return createLink(repo.DB.WithContext(ctx), progress)
}

func (repo *UserCaseProgressRepository) UpdateUserCaseProgress(ctx context.Context, permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	if err := repo.checkReferences(permissions, progress); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions).WithContext(ctx), progress)
}

func (repo *UserCaseProgressRepository) DeleteUserCaseProgress(ctx context.Context, permissions rbac.Permissions, userID, caseID uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.UserCaseProgress{}, "user_uuid = ? AND case_uuid = ?", userID, caseID)
}

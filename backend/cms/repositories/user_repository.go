package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (repo *UserRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "company_uuid", companyUUIDs)
}

func (repo *UserRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(permissions), permissions, related("Company", companyUUIDs, ""))
}

func (repo *UserRepository) GetUsers(permissions rbac.Permissions, params *dto.GetUsersParams) ([]models.User, error) {
	users := make([]models.User, 0)

	query := repo.embedded(permissions)
	query = filterUUID(query, "company_uuid", params.CompanyUUID)
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.DepartmentUUID != uuid.Nil {
		query = query.Where("uuid IN (?)", newDB(repo.DB).Model(&models.UserDepartment{}).
			Select("user_uuid").
			Where("department_uuid = ?", params.DepartmentUUID))
	}

	err := query.Find(&users).Error

	return users, err
}

func (repo *UserRepository) GetUser(permissions rbac.Permissions, id uuid.UUID) (models.User, error) {
	var user models.User

	err := repo.embedded(permissions).First(&user, "uuid = ?", id).Error

	return user, err
}

func (repo *UserRepository) EmailTaken(user *models.User) (bool, error) {
	var count int64
	err := repo.DB.Model(&models.User{}).
		Where("lower(email) = lower(?)", user.Email).
		Where("uuid <> ?", user.UUID).
		Count(&count).Error

	return count > 0, err
}

func (repo *UserRepository) CreateUser(ctx context.Context, permissions rbac.Permissions, user *models.User) error {
	if err := checkInCompany(repo.DB, permissions, ref(companyUUIDs, &user.CompanyUUID)); err != nil {
		return err
	}

	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		return rbac.AssignDefaultRoles(tx, *user)
	})
}

func (repo *UserRepository) UpdateUser(ctx context.Context, permissions rbac.Permissions, user *models.User) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		db := withoutProtectedUsers(inCompany(tx, permissions, "company_uuid", companyUUIDs), permissions)
		err := updateAll(db, user, "company_uuid", "email_verified_at", "password_hash", "password_changed_at", "totp_secret", "totp_enabled")
		if err != nil || user.Status != enums.UserStatusInactive {
			return err
		}
		return tx.Model(&models.Token{}).
			Where("user_uuid = ?", user.UUID).
			Where("revoked_at IS NULL").
			Update("revoked_at", time.Now().UTC()).Error
	})
}

func (repo *UserRepository) DeleteUser(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	db := withoutProtectedUsers(repo.scoped(permissions).WithContext(ctx), permissions)
	return deleteWhere(db, &models.User{}, "uuid = ?", id)
}

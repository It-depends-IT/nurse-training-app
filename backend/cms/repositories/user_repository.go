package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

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

func (repo *UserRepository) GetUsers(permissions rbac.Permissions) ([]models.User, error) {
	users := []models.User{}

	err := repo.scoped(permissions).Find(&users).Error

	return users, err
}

func (repo *UserRepository) GetUser(permissions rbac.Permissions, id uuid.UUID) (models.User, error) {
	var user models.User

	err := repo.scoped(permissions).First(&user, "uuid = ?", id).Error

	return user, err
}

// CreateUser creates the user with the roles their company marked as default.
func (repo *UserRepository) CreateUser(permissions rbac.Permissions, user *models.User) error {
	if err := checkInCompany(repo.DB, permissions, companyUUIDs, &user.CompanyUUID); err != nil {
		return err
	}

	return repo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		return rbac.AssignDefaultRoles(tx, *user)
	})
}

func (repo *UserRepository) UpdateUser(permissions rbac.Permissions, user *models.User) error {
	if err := checkInCompany(repo.DB, permissions, companyUUIDs, &user.CompanyUUID); err != nil {
		return err
	}

	db := withoutGeneralAdmins(repo.scoped(permissions), permissions)
	return updateAll(db, user, "created", "password_hash", "totp_secret", "totp_enabled")
}

func (repo *UserRepository) DeleteUser(permissions rbac.Permissions, id uuid.UUID) error {
	db := withoutGeneralAdmins(repo.scoped(permissions), permissions)
	return deleteWhere(db, &models.User{}, "uuid = ?", id)
}

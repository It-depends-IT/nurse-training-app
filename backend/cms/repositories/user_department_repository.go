package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserDepartmentRepository struct {
	DB *gorm.DB
}

func NewUserDepartmentRepository(db *gorm.DB) *UserDepartmentRepository {
	return &UserDepartmentRepository{
		DB: db,
	}
}

func (repo *UserDepartmentRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "user_uuid", userUUIDs)
}

func (repo *UserDepartmentRepository) GetUserDepartments(permissions rbac.Permissions) ([]models.UserDepartment, error) {
	departments := []models.UserDepartment{}

	err := repo.scoped(permissions).Find(&departments).Error

	return departments, err
}

func (repo *UserDepartmentRepository) GetUserDepartmentByID(permissions rbac.Permissions, userID, departmentID uuid.UUID) (models.UserDepartment, error) {
	var department models.UserDepartment

	err := repo.scoped(permissions).Where("user_uuid = ? AND department_uuid = ?", userID, departmentID).First(&department).Error

	return department, err
}

func (repo *UserDepartmentRepository) CreateUserDepartment(permissions rbac.Permissions, department *models.UserDepartment) error {
	if err := checkInCompany(repo.DB, permissions, userUUIDs, &department.UserUUID); err != nil {
		return err
	}
	if err := checkInCompany(repo.DB, permissions, departmentUUIDs, &department.DepartmentUUID); err != nil {
		return err
	}

	return repo.DB.Create(department).Error
}

func (repo *UserDepartmentRepository) DeleteUserDepartment(permissions rbac.Permissions, userID, departmentID uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.UserDepartment{}, "user_uuid = ? AND department_uuid = ?", userID, departmentID)
}

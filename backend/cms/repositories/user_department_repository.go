package repositories

import (
	"backend/shared/models"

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

func (repo *UserDepartmentRepository) GetUserDepartments() ([]models.UserDepartment, error) {
	var departments []models.UserDepartment

	err := repo.DB.Find(&departments).Error

	return departments, err
}

func (repo *UserDepartmentRepository) GetUserDepartmentByID(userID, departmentID string) (models.UserDepartment, error) {
	var department models.UserDepartment

	err := repo.DB.Where("user_uuid = ? AND department_uuid = ?", userID, departmentID).First(&department).Error

	return department, err
}

func (repo *UserDepartmentRepository) CreateUserDepartment(department *models.UserDepartment) error {
	return repo.DB.Create(department).Error
}

func (repo *UserDepartmentRepository) UpdateUserDepartment(department *models.UserDepartment) error {
	return repo.DB.Save(department).Error
}

func (repo *UserDepartmentRepository) DeleteUserDepartment(userID, departmentID string) error {
	return repo.DB.Delete(&models.UserDepartment{}, "user_uuid = ? AND department_uuid = ?", userID, departmentID).Error
}

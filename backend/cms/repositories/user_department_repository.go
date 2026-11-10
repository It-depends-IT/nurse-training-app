package repositories

import (
	"backend/shared/models"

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

func (repo *UserDepartmentRepository) GetUserDepartments() ([]models.UserDepartment, error) {
	departments := []models.UserDepartment{}

	err := repo.DB.Find(&departments).Error

	return departments, err
}

func (repo *UserDepartmentRepository) GetUserDepartmentByID(userID, departmentID uuid.UUID) (models.UserDepartment, error) {
	var department models.UserDepartment

	err := repo.DB.Where("user_uuid = ? AND department_uuid = ?", userID, departmentID).First(&department).Error

	return department, err
}

func (repo *UserDepartmentRepository) CreateUserDepartment(department *models.UserDepartment) error {
	return repo.DB.Create(department).Error
}

func (repo *UserDepartmentRepository) DeleteUserDepartment(userID, departmentID uuid.UUID) error {
	return deleteWhere(repo.DB, &models.UserDepartment{}, "user_uuid = ? AND department_uuid = ?", userID, departmentID)
}

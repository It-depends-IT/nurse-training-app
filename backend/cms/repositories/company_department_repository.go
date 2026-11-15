package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyDepartmentRepository struct {
	DB *gorm.DB
}

func NewCompanyDepartmentRepository(db *gorm.DB) *CompanyDepartmentRepository {
	return &CompanyDepartmentRepository{
		DB: db,
	}
}

func (repo *CompanyDepartmentRepository) GetCompanyDepartments() ([]models.CompanyDepartment, error) {
	companyDepartments := []models.CompanyDepartment{}

	err := repo.DB.Find(&companyDepartments).Error

	return companyDepartments, err
}

func (repo *CompanyDepartmentRepository) GetCompanyDepartment(id uuid.UUID) (models.CompanyDepartment, error) {
	var department models.CompanyDepartment

	err := repo.DB.First(&department, "uuid = ?", id).Error

	return department, err
}

func (repo *CompanyDepartmentRepository) CreateCompanyDepartment(department *models.CompanyDepartment) error {
	return repo.DB.Create(department).Error
}

func (repo *CompanyDepartmentRepository) UpdateCompanyDepartment(department *models.CompanyDepartment) error {
	return updateAll(repo.DB, department)
}

func (repo *CompanyDepartmentRepository) DeleteCompanyDepartment(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.CompanyDepartment{}, "uuid = ?", id)
}

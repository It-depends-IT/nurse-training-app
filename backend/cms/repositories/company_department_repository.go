package repositories

import (
	"backend/shared/models"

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
	var departments []models.CompanyDepartment

	err := repo.DB.Find(&departments).Error

	return departments, err
}

func (repo *CompanyDepartmentRepository) GetCompanyDepartment(id string) (models.CompanyDepartment, error) {
	var department models.CompanyDepartment

	err := repo.DB.First(&department, id).Error

	return department, err
}

func (repo *CompanyDepartmentRepository) CreateCompanyDepartment(department *models.CompanyDepartment) error {
	return repo.DB.Create(department).Error
}

func (repo *CompanyDepartmentRepository) UpdateCompanyDepartment(department *models.CompanyDepartment) error {
	return repo.DB.Save(department).Error
}

func (repo *CompanyDepartmentRepository) DeleteCompanyDepartment(id string) error {
	return repo.DB.Delete(&models.CompanyDepartment{}, id).Error
}

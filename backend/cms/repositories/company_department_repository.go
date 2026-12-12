package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (repo *CompanyDepartmentRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "company_uuid", companyUUIDs)
}

func (repo *CompanyDepartmentRepository) checkReferences(permissions rbac.Permissions, department *models.CompanyDepartment) error {
	return checkInCompany(repo.DB, permissions, ref(companyUUIDs, &department.CompanyUUID))
}

func (repo *CompanyDepartmentRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(permissions), permissions, related("Company", companyUUIDs, ""))
}

func (repo *CompanyDepartmentRepository) GetCompanyDepartments(permissions rbac.Permissions, params *dto.GetCompanyDepartmentsParams) ([]models.CompanyDepartment, error) {
	companyDepartments := []models.CompanyDepartment{}

	query := repo.embedded(permissions)
	query = filterUUID(query, "company_uuid", params.CompanyUUID)

	err := query.Find(&companyDepartments).Error

	return companyDepartments, err
}

func (repo *CompanyDepartmentRepository) GetCompanyDepartment(permissions rbac.Permissions, id uuid.UUID) (models.CompanyDepartment, error) {
	var department models.CompanyDepartment

	err := repo.embedded(permissions).First(&department, "uuid = ?", id).Error

	return department, err
}

func (repo *CompanyDepartmentRepository) CreateCompanyDepartment(permissions rbac.Permissions, department *models.CompanyDepartment) error {
	if err := repo.checkReferences(permissions, department); err != nil {
		return err
	}

	return repo.DB.Create(department).Error
}

func (repo *CompanyDepartmentRepository) UpdateCompanyDepartment(permissions rbac.Permissions, department *models.CompanyDepartment) error {
	if err := repo.checkReferences(permissions, department); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), department)
}

func (repo *CompanyDepartmentRepository) DeleteCompanyDepartment(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.CompanyDepartment{}, "uuid = ?", id)
}

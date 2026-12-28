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

func (repo *UserDepartmentRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(permissions), permissions,
		related("User", userUUIDs, enums.PermissionResourceUsers),
		related("Department", departmentUUIDs, enums.PermissionResourceDepartments),
	)
}

func (repo *UserDepartmentRepository) GetUserDepartments(permissions rbac.Permissions, params *dto.GetUserDepartmentsParams) ([]models.UserDepartment, error) {
	departments := []models.UserDepartment{}

	query := repo.embedded(permissions)
	query = filterUUID(query, "user_uuid", params.UserUUID)
	query = filterUUID(query, "department_uuid", params.DepartmentUUID)

	err := query.Find(&departments).Error

	return departments, err
}

func (repo *UserDepartmentRepository) GetUserDepartmentByID(permissions rbac.Permissions, userID, departmentID uuid.UUID) (models.UserDepartment, error) {
	var department models.UserDepartment

	err := repo.embedded(permissions).Where("user_uuid = ? AND department_uuid = ?", userID, departmentID).First(&department).Error

	return department, err
}

func (repo *UserDepartmentRepository) CheckReferences(permissions rbac.Permissions, department *models.UserDepartment) error {
	return checkInCompany(repo.DB, permissions,
		ref(userUUIDs, &department.UserUUID),
		ref(departmentUUIDs, &department.DepartmentUUID),
	)
}

func (repo *UserDepartmentRepository) InSameCompany(department *models.UserDepartment) (bool, error) {
	var count int64
	err := repo.DB.Model(&models.CompanyDepartment{}).
		Where("uuid = ?", department.DepartmentUUID).
		Where("company_uuid = (?)", repo.DB.Model(&models.User{}).Select("company_uuid").Where("uuid = ?", department.UserUUID)).
		Count(&count).Error

	return count > 0, err
}

func (repo *UserDepartmentRepository) CreateUserDepartment(ctx context.Context, permissions rbac.Permissions, department *models.UserDepartment) error {
	if err := repo.CheckReferences(permissions, department); err != nil {
		return err
	}

	return createLink(repo.DB.WithContext(ctx), department)
}

func (repo *UserDepartmentRepository) DeleteUserDepartment(ctx context.Context, permissions rbac.Permissions, userID, departmentID uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.UserDepartment{}, "user_uuid = ? AND department_uuid = ?", userID, departmentID)
}

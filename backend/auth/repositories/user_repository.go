package repositories

import (
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (repo *UserRepository) GetUser(id uuid.UUID) (models.User, error) {
	var user models.User

	err := repo.DB.First(&user, "uuid = ?", id).Error

	return user, err
}

func (repo *UserRepository) GetCompanyBranding(companyId uuid.UUID) (*models.CompanyBranding, error) {
	var brandings []models.CompanyBranding

	err := repo.DB.Preload("LogoAsset").Where("company_uuid = ?", companyId).Limit(1).Find(&brandings).Error
	if err != nil || len(brandings) == 0 {
		return nil, err
	}

	return &brandings[0], nil
}

func (repo *UserRepository) GetUserByEmail(email string) (models.User, error) {
	var user models.User

	err := repo.DB.First(&user, "lower(email) = lower(?)", email).Error

	return user, err
}

func (repo *UserRepository) CreateUser(ctx context.Context, user *models.User, verification *models.EmailVerification) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		verification.UserUUID = user.UUID
		return tx.Omit(clause.Associations).Create(verification).Error
	})
}

func (repo *UserRepository) UpdateTOTP(id uuid.UUID, secret *string, enabled bool) error {
	res := repo.DB.Model(&models.User{}).Where("uuid = ?", id).Updates(map[string]any{
		"totp_secret":  secret,
		"totp_enabled": enabled,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (repo *UserRepository) GetCompanyByDomain(domain string) (models.Company, error) {
	var company models.Company

	err := repo.DB.First(&company, "lower(domain) = lower(?)", domain).Error

	return company, err
}

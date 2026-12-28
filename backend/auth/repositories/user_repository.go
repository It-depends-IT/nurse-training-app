package repositories

import (
	"backend/shared/database"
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

func (repo *UserRepository) GetUserWithSecrets(id uuid.UUID) (models.User, error) {
	var user models.User

	err := database.Primary(repo.DB).First(&user, "uuid = ?", id).Error

	return user, err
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

func (repo *UserRepository) UpdateTOTP(ctx context.Context, id uuid.UUID, secret *string, enabled bool) error {
	res := repo.DB.WithContext(ctx).Model(&models.User{}).Where("uuid = ?", id).Updates(map[string]any{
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

package repositories

import (
	"backend/shared/models"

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

func (repo *UserRepository) GetUser(id uuid.UUID) (models.User, error) {
	var user models.User

	err := repo.DB.First(&user, "uuid = ?", id).Error

	return user, err
}

func (repo *UserRepository) GetUserByEmail(email string) (models.User, error) {
	var user models.User

	err := repo.DB.First(&user, "lower(email) = lower(?)", email).Error

	return user, err
}

//TODO do email verification so users can get there roles automatically instead of waiting on a admin

// CreateUser creates a self-registered user. They don't get the company's
// default roles, since nothing proves that they own their email address.
func (repo *UserRepository) CreateUser(user *models.User) error {
	return repo.DB.Create(user).Error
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

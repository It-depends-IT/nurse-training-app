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

func (repo *UserRepository) GetUsers() ([]models.User, error) {
	users := []models.User{}

	err := repo.DB.Find(&users).Error

	return users, err
}

func (repo *UserRepository) GetUser(id uuid.UUID) (models.User, error) {
	var user models.User

	err := repo.DB.First(&user, "uuid = ?", id).Error

	return user, err
}

func (repo *UserRepository) CreateUser(user *models.User) error {
	return repo.DB.Create(user).Error
}

func (repo *UserRepository) UpdateUser(user *models.User) error {
	return updateAll(repo.DB, user, "created", "password_hash", "totp_secret", "totp_enabled")
}

func (repo *UserRepository) DeleteUser(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.User{}, "uuid = ?", id)
}

package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OptionRepository struct {
	DB *gorm.DB
}

func NewOptionRepository(db *gorm.DB) *OptionRepository {
	return &OptionRepository{
		DB: db,
	}
}

func (repo *OptionRepository) GetOptions() ([]models.Option, error) {
	options := []models.Option{}

	err := repo.DB.Find(&options).Error

	return options, err
}

func (repo *OptionRepository) GetOption(id uuid.UUID) (models.Option, error) {
	var option models.Option

	err := repo.DB.First(&option, "uuid = ?", id).Error

	return option, err
}

func (repo *OptionRepository) CreateOption(option *models.Option) error {
	return repo.DB.Create(option).Error
}

func (repo *OptionRepository) UpdateOption(option *models.Option) error {
	return updateAll(repo.DB, option)
}

func (repo *OptionRepository) DeleteOption(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Option{}, "uuid = ?", id)
}

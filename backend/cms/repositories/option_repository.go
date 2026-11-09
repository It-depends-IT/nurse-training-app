package repositories

import (
	"backend/shared/models"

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
	var options []models.Option

	err := repo.DB.Find(&options).Error

	return options, err
}

func (repo *OptionRepository) GetOption(id string) (models.Option, error) {
	var option models.Option

	err := repo.DB.First(&option, id).Error

	return option, err
}

func (repo *OptionRepository) CreateOption(option *models.Option) error {
	return repo.DB.Create(option).Error
}

func (repo *OptionRepository) UpdateOption(option *models.Option) error {
	return repo.DB.Save(option).Error
}

func (repo *OptionRepository) DeleteOption(id string) error {
	return repo.DB.Delete(&models.Option{}, id).Error
}

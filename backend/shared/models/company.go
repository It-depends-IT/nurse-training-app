package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Company struct {
	UUID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	Name        *string   `gorm:"type:varchar(255)" json:"name"`
	Description *string   `gorm:"type:text" json:"description"`
	Domain      *string   `gorm:"type:varchar(255)" json:"domain"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`
}

func (Company) TableName() string { return "companies" }

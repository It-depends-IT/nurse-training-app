package models

import "github.com/google/uuid"

type Company struct {
	UUID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	Name        *string   `gorm:"type:varchar(255)" json:"name"`
	Description *string   `gorm:"type:text" json:"description"`
	Domain      *string   `gorm:"type:varchar(255)" json:"domain"`
}

func (Company) TableName() string { return "companies" }

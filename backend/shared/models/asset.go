package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Asset struct {
	UUID       uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	Collection *string    `gorm:"type:varchar(255)" json:"collection"`
	Filename   *string    `gorm:"type:varchar(255)" json:"filename"`
	Path       *string    `gorm:"type:varchar(255)" json:"-"`
	Mimetype   *string    `gorm:"type:varchar(255)" json:"mimetype"`
	Size       *int32     `gorm:"type:integer" json:"size"`
	Model      *string    `gorm:"type:varchar(255)" json:"model"`
	ModelID    *uuid.UUID `gorm:"column:model_id;type:uuid" json:"model_id"`
	CreatedAt  time.Time  `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`

	CompanyUUID *uuid.UUID `gorm:"type:uuid;index" json:"company_uuid" doc:"The company the asset belongs to. Null for assets the system generates, like certificates."`

	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	URL *string `gorm:"-" json:"url,omitempty" doc:"Public CDN link to the file, usable without a token. It changes when the file is replaced. Absent for assets the system generates, like certificates."`

	Company *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (Asset) TableName() string { return "assets" }

const AssetLinksPlugin = "models:asset-links"

type assetLinks interface {
	URL(key string) string
}

func (a *Asset) AfterFind(tx *gorm.DB) error {
	links, ok := tx.Config.Plugins[AssetLinksPlugin].(assetLinks)

	if !ok || a.Path == nil || a.CompanyUUID == nil {
		return nil
	}
	url := links.URL(*a.Path)
	a.URL = &url
	return nil
}

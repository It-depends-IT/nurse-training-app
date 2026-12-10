package models

import "github.com/google/uuid"

type CompanyBranding struct {
	UUID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CompanyUUID    uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"company_uuid"`
	PrimaryColor   string     `gorm:"type:varchar(7);not null" json:"primary_color" doc:"Hex color code, like #1a2b3c"`
	SecondaryColor string     `gorm:"type:varchar(7);not null" json:"secondary_color" doc:"Hex color code, like #1a2b3c"`
	LogoAssetUUID  *uuid.UUID `gorm:"type:uuid" json:"logo_asset_uuid" doc:"The company logo, an asset of the same company. Null when there is no logo."`

	Company   *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
	LogoAsset *Asset   `gorm:"foreignKey:LogoAssetUUID;references:UUID;constraint:OnDelete:SET NULL" json:"logo_asset,omitempty"`
}

func (CompanyBranding) TableName() string { return "company_brandings" }

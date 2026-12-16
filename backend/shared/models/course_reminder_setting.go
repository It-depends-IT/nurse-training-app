package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseReminderSetting struct {
	UUID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CompanyUUID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_course_reminder_settings_active_company,where:deleted_at IS NULL" json:"company_uuid"`
	Enabled        bool      `gorm:"not null;default:false" json:"enabled" doc:"Whether the company's trainees receive reminders"`
	SendHour       int32     `gorm:"type:integer;not null;default:9" json:"send_hour" doc:"Reminders are sent from this hour of the day on (0-23, Dutch time)"`
	InactivityDays int32     `gorm:"type:integer;not null;default:7" json:"inactivity_days" doc:"Days without progress in any case before a trainee with an unfinished module is reminded. A module only counts once the trainee has had it this long."`
	IntervalDays   int32     `gorm:"type:integer;not null;default:7" json:"interval_days" doc:"Days between two reminders to the same trainee"`
	MaxReminders   int32     `gorm:"type:integer;not null;default:3" json:"max_reminders" doc:"Reminders a trainee receives at most until they make progress again"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Company *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (CourseReminderSetting) TableName() string { return "course_reminder_settings" }

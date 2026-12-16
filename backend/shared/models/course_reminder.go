package models

import (
	"time"

	"github.com/google/uuid"
)

type CourseReminder struct {
	UUID      uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	UserUUID  uuid.UUID  `gorm:"type:uuid;not null;index:idx_course_reminders_user_created,priority:1" json:"user_uuid"`
	CreatedAt time.Time  `gorm:"type:timestamp;not null;default:now();index:idx_course_reminders_user_created,priority:2" json:"created_at"`
	SentAt    *time.Time `gorm:"type:timestamp" json:"sent_at" doc:"When the reminder was emailed to the user"`
	QueuedAt  *time.Time `gorm:"type:timestamp;index:idx_course_reminders_pending,where:sent_at IS NULL" json:"-"`

	User *User `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

func (CourseReminder) TableName() string { return "course_reminders" }

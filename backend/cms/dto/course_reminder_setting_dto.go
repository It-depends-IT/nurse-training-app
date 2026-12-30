package dto

import (
	"backend/shared/models"

	"github.com/google/uuid"
)

type CourseReminderSettingDto struct {
	CompanyUUID    uuid.UUID `json:"company_uuid"`
	Enabled        bool      `json:"enabled" doc:"Whether the company's trainees receive reminders"`
	SendHour       int32     `json:"send_hour" minimum:"0" maximum:"23" example:"9" doc:"Reminders are sent from this hour of the day on (Dutch time)"`
	InactivityDays int32     `json:"inactivity_days" minimum:"1" maximum:"365" example:"7" doc:"Days without progress before a trainee with an unfinished module is reminded"`
	IntervalDays   int32     `json:"interval_days" minimum:"1" maximum:"365" example:"7" doc:"Days between two reminders to the same trainee"`
	MaxReminders   int32     `json:"max_reminders" minimum:"1" maximum:"100" example:"3" doc:"Reminders a trainee receives at most until they make progress again"`
}

func (in CourseReminderSettingDto) ToModel(id uuid.UUID) models.CourseReminderSetting {
	return models.CourseReminderSetting{
		UUID:           id,
		CompanyUUID:    in.CompanyUUID,
		Enabled:        in.Enabled,
		SendHour:       in.SendHour,
		InactivityDays: in.InactivityDays,
		IntervalDays:   in.IntervalDays,
		MaxReminders:   in.MaxReminders,
	}
}

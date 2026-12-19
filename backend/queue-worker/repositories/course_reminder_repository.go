package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Held while scheduling, so worker replicas never schedule the same reminder twice.
const courseReminderLock int64 = 0x6e74615f72656d // "nta_rem"

type CourseReminderRepository struct {
	DB *gorm.DB
}

func NewCourseReminderRepository(db *gorm.DB) *CourseReminderRepository {
	return &CourseReminderRepository{
		DB: db,
	}
}

type ModuleProgress struct {
	UUID      uuid.UUID
	Title     *string
	Total     int64
	Completed int64
}

// The trainees of companies whose reminders are enabled and due by sendHour, who
// have an unfinished module, haven't made progress for the company's
// inactivity_days, weren't reminded in the last interval_days and got fewer than
// max_reminders since their last progress. Days are counted in calendar days
// from today (midnight, Dutch time), so reminders go out at the same hour every
// day no matter when the trainee was last active.
//
// A trainee's last activity is their last progress update, or when they were
// created. A module only counts once the trainee has had it for inactivity_days,
// so a new module or department doesn't trigger a reminder at once.
const scheduleCourseRemindersSQL = `
INSERT INTO course_reminders (user_uuid)
SELECT users.uuid
FROM users
JOIN course_reminder_settings settings
	ON settings.company_uuid = users.company_uuid
	AND settings.deleted_at IS NULL
	AND settings.enabled
	AND settings.send_hour <= @hour
CROSS JOIN LATERAL (
	SELECT GREATEST(users.created_at, MAX(progress.updated_at)) AS at
	FROM user_case_progress progress
	WHERE progress.user_uuid = users.uuid
		AND progress.deleted_at IS NULL
) activity
CROSS JOIN LATERAL (
	SELECT
		COUNT(*) FILTER (WHERE reminders.created_at > activity.at) AS since_activity,
		MAX(reminders.created_at) AS last
	FROM course_reminders reminders
	WHERE reminders.user_uuid = users.uuid
) sent
WHERE users.deleted_at IS NULL
	AND users.status <> @inactive
	AND users.email_verified_at IS NOT NULL
	AND activity.at < CAST(@today AS timestamp) - make_interval(days => settings.inactivity_days - 1)
	AND (sent.last IS NULL OR sent.last < CAST(@today AS timestamp) - make_interval(days => settings.interval_days - 1))
	AND sent.since_activity < settings.max_reminders
	AND EXISTS (
		SELECT 1
		FROM user_departments
		JOIN modules
			ON modules.department_uuid = user_departments.department_uuid
			AND modules.deleted_at IS NULL
			AND modules.status = @published
		WHERE user_departments.user_uuid = users.uuid
			AND user_departments.deleted_at IS NULL
			AND GREATEST(modules.created_at, user_departments.created_at) <
				CAST(@today AS timestamp) - make_interval(days => settings.inactivity_days - 1)
			AND EXISTS (
				SELECT 1
				FROM cases
				LEFT JOIN user_case_progress progress
					ON progress.case_uuid = cases.uuid
					AND progress.user_uuid = users.uuid
					AND progress.status = @completed
					AND progress.deleted_at IS NULL
				WHERE cases.module_uuid = modules.uuid
					AND cases.deleted_at IS NULL
					AND cases.status = @published
					AND progress.case_uuid IS NULL
			)
	)
ORDER BY users.uuid
LIMIT @limit
RETURNING uuid, user_uuid, created_at`

func (repo *CourseReminderRepository) ScheduleCourseReminders(
	ctx context.Context,
	today time.Time,
	hour int,
	limit int,
) ([]models.CourseReminder, error) {
	reminders := []models.CourseReminder{}

	err := repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked bool
		if err := tx.Raw("SELECT pg_try_advisory_xact_lock(?)", courseReminderLock).Scan(&locked).Error; err != nil {
			return err
		}
		if !locked {
			return nil
		}

		return tx.Raw(scheduleCourseRemindersSQL, map[string]any{
			"today":     today,
			"hour":      hour,
			"limit":     limit,
			"inactive":  enums.UserStatusInactive,
			"published": enums.ContentStatusPublished,
			"completed": enums.CaseStatusCompleted,
		}).Scan(&reminders).Error
	})

	return reminders, err
}

func (repo *CourseReminderRepository) GetCourseReminder(ctx context.Context, id uuid.UUID) (models.CourseReminder, error) {
	var reminder models.CourseReminder

	err := repo.DB.WithContext(ctx).
		Preload("User.Company").
		Where("uuid = ?", id).
		First(&reminder).Error

	return reminder, err
}

func (repo *CourseReminderRepository) GetEnabledSetting(ctx context.Context, companyId uuid.UUID) (models.CourseReminderSetting, error) {
	var setting models.CourseReminderSetting

	err := repo.DB.WithContext(ctx).
		Where("company_uuid = ?", companyId).
		Where("enabled").
		First(&setting).Error

	return setting, err
}

func (repo *CourseReminderRepository) GetUnfinishedModules(ctx context.Context, userId uuid.UUID) ([]ModuleProgress, error) {
	modules := []ModuleProgress{}

	departments := repo.DB.Model(&models.UserDepartment{}).
		Select("department_uuid").
		Where("user_uuid = ?", userId)

	err := repo.DB.WithContext(ctx).Model(&models.Module{}).
		Select("modules.uuid, modules.title, COUNT(cases.uuid) AS total, COUNT(progress.case_uuid) AS completed").
		Joins("JOIN cases ON cases.module_uuid = modules.uuid AND cases.deleted_at IS NULL AND cases.status = ?",
			enums.ContentStatusPublished).
		Joins("LEFT JOIN user_case_progress progress ON progress.case_uuid = cases.uuid "+
			"AND progress.user_uuid = ? AND progress.status = ? AND progress.deleted_at IS NULL",
			userId, enums.CaseStatusCompleted).
		Where("modules.status = ?", enums.ContentStatusPublished).
		Where("modules.department_uuid IN (?)", departments).
		Group("modules.uuid, modules.title").
		Having("COUNT(progress.case_uuid) < COUNT(cases.uuid)").
		Order("modules.title, modules.uuid").
		Scan(&modules).Error

	return modules, err
}

func (repo *CourseReminderRepository) CancelCourseReminder(ctx context.Context, id uuid.UUID) error {
	return repo.DB.WithContext(ctx).
		Where("uuid = ?", id).
		Where("sent_at IS NULL").
		Delete(&models.CourseReminder{}).Error
}

func (repo *CourseReminderRepository) MarkCourseReminderSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.CourseReminder{}).Where("uuid = ?", id).Update("sent_at", sentAt).Error
}

func (repo *CourseReminderRepository) GetPendingCourseReminders(
	ctx context.Context,
	createdAfter time.Time,
	createdBefore time.Time,
	queuedBefore time.Time,
	limit int,
) ([]models.CourseReminder, error) {
	reminders := []models.CourseReminder{}

	err := repo.DB.WithContext(ctx).
		Select("uuid", "queued_at").
		Where("sent_at IS NULL").
		Where("created_at > ? AND created_at <= ?", createdAfter, createdBefore).
		Where("queued_at IS NULL OR queued_at <= ?", queuedBefore).
		Order("created_at").
		Limit(limit).
		Find(&reminders).Error

	return reminders, err
}

func (repo *CourseReminderRepository) ClaimCourseReminder(ctx context.Context, reminder models.CourseReminder, queuedAt time.Time) (bool, error) {
	res := repo.DB.WithContext(ctx).Model(&models.CourseReminder{}).
		Where("uuid = ?", reminder.UUID).
		Where(queuedAtIs(reminder.QueuedAt)).
		Update("queued_at", queuedAt)

	return res.RowsAffected == 1, res.Error
}

func (repo *CourseReminderRepository) ReleaseCourseReminder(ctx context.Context, reminder models.CourseReminder, claimedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.CourseReminder{}).
		Where("uuid = ?", reminder.UUID).
		Where("queued_at = ?", claimedAt).
		Update("queued_at", reminder.QueuedAt).Error
}

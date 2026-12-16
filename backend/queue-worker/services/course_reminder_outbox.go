package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/queue"
	"context"
	"time"
)

const (
	courseReminderGrace        = 2 * time.Minute
	courseReminderRequeueAfter = time.Hour
	courseReminderMaxAge       = 24 * time.Hour
)

type CourseReminderPublisher interface {
	PublishCourseReminder(ctx context.Context, message queue.CourseReminderMessage) error
}

type CourseReminderOutbox struct {
	Repo      *repositories.CourseReminderRepository
	Publisher CourseReminderPublisher
}

func (o CourseReminderOutbox) Pending(ctx context.Context, now time.Time, limit int) ([]models.CourseReminder, error) {
	return o.Repo.GetPendingCourseReminders(ctx,
		now.Add(-courseReminderMaxAge), now.Add(-courseReminderGrace), now.Add(-courseReminderRequeueAfter), limit)
}

func (o CourseReminderOutbox) Claim(ctx context.Context, reminder models.CourseReminder, now time.Time) (bool, error) {
	return o.Repo.ClaimCourseReminder(ctx, reminder, now)
}

func (o CourseReminderOutbox) Release(ctx context.Context, reminder models.CourseReminder, claimedAt time.Time) error {
	return o.Repo.ReleaseCourseReminder(ctx, reminder, claimedAt)
}

func (o CourseReminderOutbox) Publish(ctx context.Context, reminder models.CourseReminder) error {
	return o.Publisher.PublishCourseReminder(ctx, queue.CourseReminderMessage{CourseReminderUUID: reminder.UUID})
}

func (o CourseReminderOutbox) ID(reminder models.CourseReminder) string {
	return reminder.UUID.String()
}

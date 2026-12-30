package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/resilience"
	"backend/shared/util"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	courseReminderBatch      = 500
	courseReminderMaxBatches = 20
)

type CourseReminderScheduler struct {
	Repo     *repositories.CourseReminderRepository
	Outbox   Outbox[models.CourseReminder]
	Interval time.Duration
	Logger   *slog.Logger
	db       *resilience.Guard
}

func NewCourseReminderScheduler(
	repo *repositories.CourseReminderRepository,
	outbox Outbox[models.CourseReminder],
	interval time.Duration,
	db *resilience.Guard,
	logger *slog.Logger,
) *CourseReminderScheduler {
	return &CourseReminderScheduler{
		Repo:     repo,
		Outbox:   outbox,
		Interval: interval,
		Logger:   logger.With("component", "course-reminder-scheduler"),
		db:       db,
	}
}

func (s *CourseReminderScheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()

	for {
		scheduled, queued, err := s.Schedule(ctx, time.Now().UTC().Truncate(time.Microsecond))
		if err != nil && ctx.Err() == nil {
			s.Logger.Warn("scheduling course reminders failed, retrying next run",
				"error", err, "scheduled", scheduled, "queued", queued)
		} else if scheduled > 0 {
			s.Logger.Info("scheduled course reminders", "count", scheduled, "queued", queued)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *CourseReminderScheduler) Schedule(ctx context.Context, now time.Time) (int, int, error) {
	local := now.In(util.DutchLocation)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, util.DutchLocation).UTC()

	scheduled, queued := 0, 0
	for range courseReminderMaxBatches {
		reminders, err := resilience.Get(ctx, s.db, func(ctx context.Context) ([]models.CourseReminder, error) {
			return s.Repo.ScheduleCourseReminders(ctx, today, local.Hour(), courseReminderBatch)
		})
		if err != nil {
			return scheduled, queued, fmt.Errorf("schedule course reminders: %w", err)
		}
		scheduled += len(reminders)

		published, err := publish(ctx, s.Outbox, reminders, now, s.Logger)
		queued += published
		if err != nil {
			return scheduled, queued, fmt.Errorf("queue course reminders: %w", err)
		}

		if len(reminders) < courseReminderBatch {
			break
		}
	}

	return scheduled, queued, nil
}

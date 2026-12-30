package services

import (
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/resilience"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrCourseReminderNotFound  = errors.New("course reminder not found")
	ErrCourseReminderCancelled = errors.New("course reminder is no longer needed")
)

type CourseReminderMailer interface {
	Send(ctx context.Context, message mailer.Message) error
	Available() bool
	WaitUntilAvailable(ctx context.Context) error
}

type CourseReminderService struct {
	Repo        *repositories.CourseReminderRepository
	Mailer      CourseReminderMailer
	Branding    *BrandingLoader
	FrontendURL string
	db          *resilience.Guard
}

func NewCourseReminderService(
	repo *repositories.CourseReminderRepository,
	mailer CourseReminderMailer,
	branding *BrandingLoader,
	frontendURL string,
	db *resilience.Guard,
) *CourseReminderService {
	return &CourseReminderService{
		Repo:        repo,
		Mailer:      mailer,
		Branding:    branding,
		FrontendURL: frontendURL,
		db:          db,
	}
}

func (s *CourseReminderService) Ready() bool {
	return s.db.Available() && s.Mailer.Available()
}

func (s *CourseReminderService) WaitUntilReady(ctx context.Context) error {
	if err := s.db.WaitUntilAvailable(ctx); err != nil {
		return err
	}
	return s.Mailer.WaitUntilAvailable(ctx)
}

func (s *CourseReminderService) SendCourseReminder(ctx context.Context, id uuid.UUID) (bool, error) {
	reminder, err := resilience.Get(ctx, s.db, func(ctx context.Context) (models.CourseReminder, error) {
		return s.Repo.GetCourseReminder(ctx, id)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrCourseReminderNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get course reminder: %w", err)
	}

	if reminder.SentAt != nil {
		return false, nil
	}

	modules, err := s.unfinishedModules(ctx, reminder.User)
	if err != nil {
		return false, err
	}
	if len(modules) == 0 {
		err := s.db.Run(ctx, func(ctx context.Context) error {
			return s.Repo.CancelCourseReminder(ctx, id)
		})
		if err != nil {
			return false, fmt.Errorf("cancel course reminder: %w", err)
		}
		return false, ErrCourseReminderCancelled
	}

	branding := s.Branding.ForEmail(ctx, reminder.User.CompanyUUID)
	message, err := courseReminderEmail(*reminder.User, modules, s.FrontendURL, branding)
	if err != nil {
		return false, err
	}
	if err := s.Mailer.Send(ctx, message); err != nil {
		return false, err
	}

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.MarkCourseReminderSent(ctx, id, time.Now().UTC())
	})
	if err != nil {
		return true, fmt.Errorf("mark course reminder as sent: %w", err)
	}

	return true, nil
}

func (s *CourseReminderService) unfinishedModules(ctx context.Context, user *models.User) ([]repositories.ModuleProgress, error) {
	if user == nil || user.Status == enums.UserStatusInactive || user.EmailVerifiedAt == nil {
		return nil, nil
	}

	_, err := resilience.Get(ctx, s.db, func(ctx context.Context) (models.CourseReminderSetting, error) {
		return s.Repo.GetEnabledSetting(ctx, user.CompanyUUID)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get course reminder setting: %w", err)
	}

	modules, err := resilience.Get(ctx, s.db, func(ctx context.Context) ([]repositories.ModuleProgress, error) {
		return s.Repo.GetUnfinishedModules(ctx, user.UUID)
	})
	if err != nil {
		return nil, fmt.Errorf("get unfinished modules: %w", err)
	}

	return modules, nil
}

func courseReminderEmail(user models.User, modules []repositories.ModuleProgress, frontendURL string, branding companyBranding) (mailer.Message, error) {
	items := make([]emailProgressItem, len(modules))
	for i, module := range modules {
		title := "Naamloze module"
		if module.Title != nil && strings.TrimSpace(*module.Title) != "" {
			title = strings.TrimSpace(*module.Title)
		}
		items[i] = emailProgressItem{
			Title:     title,
			Label:     fmt.Sprintf("%d van %d %s afgerond", module.Completed, module.Total, plural(module.Total, "casus", "casussen")),
			Completed: module.Completed,
			Total:     module.Total,
		}
	}

	blocks := []emailBlock{
		paragraph("U heeft al even niet aan uw training gewerkt. Deze modules heeft u nog niet afgerond:"),
		progress(items),
	}
	if frontendURL != "" {
		blocks = append(blocks, paragraph("Ga verder waar u gebleven was:"), button("Verder met de training", frontendURL))
	} else {
		blocks = append(blocks, paragraph("Log in om verder te gaan waar u gebleven was."))
	}

	return brandedEmail{
		To:       user,
		Subject:  "Herinnering: uw training staat nog open",
		Title:    "Uw training staat nog open",
		Greeting: greeting(user, "Beste gebruiker"),
		Blocks:   blocks,
		Branding: branding,
	}.message()
}

func plural(n int64, one string, many string) string {
	if n == 1 {
		return one
	}
	return many
}

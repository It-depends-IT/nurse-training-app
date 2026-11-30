package services

import (
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/resilience"
	"backend/shared/util"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The frontend page that reads the token from the query and posts it to /api/auth/password/reset.
const passwordResetPath = "/reset-password"

var (
	ErrPasswordResetNotFound = errors.New("password reset not found")
	ErrPasswordResetExpired  = errors.New("password reset has expired or was used")
)

type PasswordResetMailer interface {
	Send(ctx context.Context, message mailer.Message) error
	Available() bool
	WaitUntilAvailable(ctx context.Context) error
}

type PasswordResetService struct {
	Repo   *repositories.PasswordResetRepository
	Mailer PasswordResetMailer
	db     *resilience.Guard
}

func NewPasswordResetService(
	repo *repositories.PasswordResetRepository,
	mailer PasswordResetMailer,
	db *resilience.Guard,
) *PasswordResetService {
	return &PasswordResetService{
		Repo:   repo,
		Mailer: mailer,
		db:     db,
	}
}

func (s *PasswordResetService) Ready() bool {
	return s.db.Available() && s.Mailer.Available()
}

func (s *PasswordResetService) WaitUntilReady(ctx context.Context) error {
	if err := s.db.WaitUntilAvailable(ctx); err != nil {
		return err
	}
	return s.Mailer.WaitUntilAvailable(ctx)
}

func (s *PasswordResetService) SendPasswordReset(ctx context.Context, id uuid.UUID) (bool, error) {
	reset, err := resilience.Get(ctx, s.db, func(ctx context.Context) (models.PasswordReset, error) {
		return s.Repo.GetPasswordReset(ctx, id)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrPasswordResetNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get password reset: %w", err)
	}

	if reset.SentAt != nil {
		return false, nil
	}
	if reset.UsedAt != nil || !reset.ExpiresAt.After(time.Now().UTC()) {
		return false, ErrPasswordResetExpired
	}

	token, hash := util.NewPasswordResetToken()

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.SetPasswordResetToken(ctx, id, hash)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrPasswordResetExpired
	}
	if err != nil {
		return false, fmt.Errorf("store password reset token: %w", err)
	}

	if err := s.Mailer.Send(ctx, passwordResetEmail(reset, token)); err != nil {
		return false, err
	}

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.MarkPasswordResetSent(ctx, id, time.Now().UTC())
	})
	if err != nil {
		return true, fmt.Errorf("mark password reset as sent: %w", err)
	}

	return true, nil
}

func passwordResetEmail(reset models.PasswordReset, token string) mailer.Message {
	user := *reset.User

	greeting := "Beste gebruiker"
	if user.NameFirst != nil {
		greeting = "Beste " + *user.NameFirst
	}

	lines := []string{
		greeting + ",",
		"",
		"We hebben een verzoek ontvangen om het wachtwoord van uw account te herstellen.",
	}
	if link, ok := passwordResetLink(reset, token); ok {
		lines = append(lines,
			"Klik op de onderstaande link om een nieuw wachtwoord in te stellen:",
			"",
			link,
			"",
			"Werkt de link niet? Gebruik dan deze code: "+token,
		)
	} else {
		lines = append(lines,
			"Gebruik de onderstaande code om een nieuw wachtwoord in te stellen:",
			"",
			token,
		)
	}

	body := strings.Join(append(lines,
		"",
		"De code is geldig tot "+util.DutchDateTime(reset.ExpiresAt)+" en kan één keer worden gebruikt.",
		"",
		"Heeft u dit niet aangevraagd? Dan kunt u deze e-mail negeren; uw wachtwoord blijft ongewijzigd.",
	), "\n")

	return mailer.Message{
		ToName:    recipientName(user),
		ToAddress: user.Email,
		Subject:   "Wachtwoord herstellen",
		Body:      body,
	}
}

func passwordResetLink(reset models.PasswordReset, token string) (string, bool) {
	if reset.Origin == nil {
		return "", false
	}

	link, err := url.Parse(*reset.Origin)
	if err != nil {
		return "", false
	}

	link.Path = passwordResetPath
	link.RawQuery = url.Values{"token": {token}}.Encode()

	return link.String(), true
}

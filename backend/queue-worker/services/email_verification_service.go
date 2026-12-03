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
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The frontend page that reads the token from the query and posts it to /api/auth/email/verify.
const emailVerificationPath = "/verify-email"

var (
	ErrEmailVerificationNotFound = errors.New("email verification not found")
	ErrEmailVerificationExpired  = errors.New("email verification has expired or was used")
)

type EmailVerificationMailer interface {
	Send(ctx context.Context, message mailer.Message) error
	Available() bool
	WaitUntilAvailable(ctx context.Context) error
}

type EmailVerificationService struct {
	Repo   *repositories.EmailVerificationRepository
	Mailer EmailVerificationMailer
	db     *resilience.Guard
}

func NewEmailVerificationService(
	repo *repositories.EmailVerificationRepository,
	mailer EmailVerificationMailer,
	db *resilience.Guard,
) *EmailVerificationService {
	return &EmailVerificationService{
		Repo:   repo,
		Mailer: mailer,
		db:     db,
	}
}

func (s *EmailVerificationService) Ready() bool {
	return s.db.Available() && s.Mailer.Available()
}

func (s *EmailVerificationService) WaitUntilReady(ctx context.Context) error {
	if err := s.db.WaitUntilAvailable(ctx); err != nil {
		return err
	}
	return s.Mailer.WaitUntilAvailable(ctx)
}

func (s *EmailVerificationService) SendEmailVerification(ctx context.Context, id uuid.UUID) (bool, error) {
	verification, err := resilience.Get(ctx, s.db, func(ctx context.Context) (models.EmailVerification, error) {
		return s.Repo.GetEmailVerification(ctx, id)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrEmailVerificationNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get email verification: %w", err)
	}

	if verification.SentAt != nil {
		return false, nil
	}
	if verification.UsedAt != nil || !verification.ExpiresAt.After(time.Now().UTC()) {
		return false, ErrEmailVerificationExpired
	}

	token, hash := util.NewOneTimeToken()

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.SetEmailVerificationToken(ctx, id, hash)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrEmailVerificationExpired
	}
	if err != nil {
		return false, fmt.Errorf("store email verification token: %w", err)
	}

	if err := s.Mailer.Send(ctx, emailVerificationEmail(verification, token)); err != nil {
		return false, err
	}

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.MarkEmailVerificationSent(ctx, id, time.Now().UTC())
	})
	if err != nil {
		return true, fmt.Errorf("mark email verification as sent: %w", err)
	}

	return true, nil
}

func emailVerificationEmail(verification models.EmailVerification, token string) mailer.Message {
	user := *verification.User

	greeting := "Beste gebruiker"
	if user.NameFirst != nil {
		greeting = "Beste " + *user.NameFirst
	}

	lines := []string{
		greeting + ",",
		"",
		"Bedankt voor uw registratie. Bevestig uw e-mailadres en kies een wachtwoord om in te kunnen loggen.",
	}
	if link, ok := tokenLink(verification.Origin, emailVerificationPath, token); ok {
		lines = append(lines,
			"Klik op de onderstaande link om uw e-mailadres te bevestigen en een wachtwoord te kiezen:",
			"",
			link,
			"",
			"Werkt de link niet? Gebruik dan deze code: "+token,
		)
	} else {
		lines = append(lines,
			"Gebruik de onderstaande code om uw e-mailadres te bevestigen en een wachtwoord te kiezen:",
			"",
			token,
		)
	}

	body := strings.Join(append(lines,
		"",
		"De code is geldig tot "+util.DutchDateTime(verification.ExpiresAt)+" en kan één keer worden gebruikt.",
		"",
		"Heeft u zich niet geregistreerd? Dan kunt u deze e-mail negeren.",
	), "\n")

	return mailer.Message{
		ToName:    recipientName(user),
		ToAddress: user.Email,
		Subject:   "E-mailadres bevestigen",
		Body:      body,
	}
}

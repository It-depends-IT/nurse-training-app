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
	Repo     *repositories.EmailVerificationRepository
	Mailer   EmailVerificationMailer
	Branding *BrandingLoader
	db       *resilience.Guard
}

func NewEmailVerificationService(
	repo *repositories.EmailVerificationRepository,
	mailer EmailVerificationMailer,
	branding *BrandingLoader,
	db *resilience.Guard,
) *EmailVerificationService {
	return &EmailVerificationService{
		Repo:     repo,
		Mailer:   mailer,
		Branding: branding,
		db:       db,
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

	branding := s.Branding.ForEmail(ctx, verification.User.CompanyUUID)
	message, err := emailVerificationEmail(verification, token, branding)
	if err != nil {
		return false, err
	}
	if err := s.Mailer.Send(ctx, message); err != nil {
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

func emailVerificationEmail(verification models.EmailVerification, token string, branding companyBranding) (mailer.Message, error) {
	user := *verification.User

	blocks := []emailBlock{
		paragraph("Bedankt voor uw registratie. Bevestig uw e-mailadres en kies een wachtwoord om in te kunnen loggen."),
	}
	if link, ok := tokenLink(verification.Origin, emailVerificationPath, token); ok {
		blocks = append(blocks,
			paragraph("Klik op de onderstaande link om uw e-mailadres te bevestigen en een wachtwoord te kiezen:"),
			button("E-mailadres bevestigen", link),
			paragraph("Werkt de link niet? Gebruik dan deze code:"),
		)
	} else {
		blocks = append(blocks,
			paragraph("Gebruik de onderstaande code om uw e-mailadres te bevestigen en een wachtwoord te kiezen:"),
		)
	}
	blocks = append(blocks,
		code(token),
		paragraph("De code is geldig tot "+util.DutchDateTime(verification.ExpiresAt)+" en kan één keer worden gebruikt."),
		note("Heeft u zich niet geregistreerd? Dan kunt u deze e-mail negeren."),
	)

	return brandedEmail{
		To:       user,
		Subject:  "E-mailadres bevestigen",
		Title:    "Bevestig uw e-mailadres",
		Greeting: greeting(user, "Beste gebruiker"),
		Blocks:   blocks,
		Branding: branding,
	}.message()
}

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
	Repo     *repositories.PasswordResetRepository
	Mailer   PasswordResetMailer
	Branding *BrandingLoader
	db       *resilience.Guard
}

func NewPasswordResetService(
	repo *repositories.PasswordResetRepository,
	mailer PasswordResetMailer,
	branding *BrandingLoader,
	db *resilience.Guard,
) *PasswordResetService {
	return &PasswordResetService{
		Repo:     repo,
		Mailer:   mailer,
		Branding: branding,
		db:       db,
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

	token, hash := util.NewOneTimeToken()

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.SetPasswordResetToken(ctx, id, hash)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrPasswordResetExpired
	}
	if err != nil {
		return false, fmt.Errorf("store password reset token: %w", err)
	}

	branding := s.Branding.ForEmail(ctx, reset.User.CompanyUUID)
	message, err := passwordResetEmail(reset, token, branding)
	if err != nil {
		return false, err
	}
	if err := s.Mailer.Send(ctx, message); err != nil {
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

func passwordResetEmail(reset models.PasswordReset, token string, branding companyBranding) (mailer.Message, error) {
	user := *reset.User

	blocks := []emailBlock{
		paragraph("We hebben een verzoek ontvangen om het wachtwoord van uw account te herstellen."),
	}
	if link, ok := tokenLink(reset.Origin, passwordResetPath, token); ok {
		blocks = append(blocks,
			paragraph("Klik op de onderstaande link om een nieuw wachtwoord in te stellen:"),
			button("Nieuw wachtwoord instellen", link),
			paragraph("Werkt de link niet? Gebruik dan deze code:"),
		)
	} else {
		blocks = append(blocks,
			paragraph("Gebruik de onderstaande code om een nieuw wachtwoord in te stellen:"),
		)
	}
	blocks = append(blocks,
		code(token),
		paragraph("De code is geldig tot "+util.DutchDateTime(reset.ExpiresAt)+" en kan één keer worden gebruikt."),
		note("Heeft u dit niet aangevraagd? Dan kunt u deze e-mail negeren; uw wachtwoord blijft ongewijzigd."),
	)

	return brandedEmail{
		To:       user,
		Subject:  "Wachtwoord herstellen",
		Title:    "Wachtwoord herstellen",
		Greeting: greeting(user, "Beste gebruiker"),
		Blocks:   blocks,
		Branding: branding,
	}.message()
}

func tokenLink(origin *string, path string, token string) (string, bool) {
	if origin == nil {
		return "", false
	}

	link, err := url.Parse(*origin)
	if err != nil {
		return "", false
	}

	link.Path = path
	link.RawQuery = url.Values{"token": {token}}.Encode()

	return link.String(), true
}

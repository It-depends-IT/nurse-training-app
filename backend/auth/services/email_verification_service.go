package services

import (
	"backend/auth/repositories"
	"backend/shared/audit"
	"backend/shared/cache"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/queue"
	"backend/shared/util"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	emailVerificationTTL      = 24 * time.Hour
	emailVerificationCooldown = time.Minute
)

var ErrInvalidEmailVerification = errors.New("invalid or expired email verification token")

type EmailVerificationPublisher interface {
	PublishEmailVerification(ctx context.Context, message queue.EmailVerificationMessage) error
}

type EmailVerificationService struct {
	Repo           *repositories.EmailVerificationRepository
	Users          *repositories.UserRepository
	Publisher      EmailVerificationPublisher
	AllowedOrigins []string
	Logger         *slog.Logger
}

func NewEmailVerificationService(
	repo *repositories.EmailVerificationRepository,
	users *repositories.UserRepository,
	publisher EmailVerificationPublisher,
	allowedOrigins []string,
	logger *slog.Logger,
) *EmailVerificationService {
	return &EmailVerificationService{
		Repo:           repo,
		Users:          users,
		Publisher:      publisher,
		AllowedOrigins: allowedOrigins,
		Logger:         logger,
	}
}

func (s *EmailVerificationService) newEmailVerification(origin string, now time.Time) models.EmailVerification {
	return models.EmailVerification{
		UUID:      uuid.New(),
		Origin:    allowedOrigin(s.AllowedOrigins, origin),
		ExpiresAt: now.Add(emailVerificationTTL),
		CreatedAt: now,
	}
}

func (s *EmailVerificationService) ResendEmailVerification(ctx context.Context, email string, origin string) error {
	user, err := s.Users.GetUserByEmail(normalizeEmail(email))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	if user.Status == enums.UserStatusInactive || user.EmailVerifiedAt != nil {
		return nil
	}

	now := time.Now().UTC()

	recent, err := s.Repo.HasEmailVerificationSince(ctx, user.UUID, now.Add(-emailVerificationCooldown))
	if err != nil {
		return fmt.Errorf("check recent email verifications: %w", err)
	}
	if recent {
		return nil
	}

	verification := s.newEmailVerification(origin, now)
	verification.UserUUID = user.UUID
	if err := s.Repo.CreateEmailVerification(ctx, &verification); err != nil {
		return fmt.Errorf("create email verification: %w", err)
	}

	s.queue(ctx, verification)
	return nil
}

func (s *EmailVerificationService) queue(ctx context.Context, verification models.EmailVerification) {
	publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()

	err := s.Publisher.PublishEmailVerification(publishCtx, queue.EmailVerificationMessage{
		EmailVerificationUUID: verification.UUID,
	})
	if err != nil {
		s.Logger.Warn("failed to queue email verification, deferred to the reconciler",
			"email_verification_uuid", verification.UUID, "error", err)
		return
	}

	if err := s.Repo.MarkEmailVerificationQueued(publishCtx, verification.UUID, time.Now().UTC()); err != nil {
		s.Logger.Warn("failed to mark email verification as queued", "email_verification_uuid", verification.UUID, "error", err)
	}
}

func (s *EmailVerificationService) VerifyEmail(ctx context.Context, token, password, confirmation string) error {
	if password != confirmation {
		return ErrPasswordMismatch
	}

	now := time.Now().UTC()

	verification, err := s.Repo.GetValidEmailVerification(ctx, util.HashOneTimeToken(token), now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidEmailVerification
	}
	if err != nil {
		return err
	}

	if verification.User.Status == enums.UserStatusInactive {
		return ErrInactiveUser
	}

	ctx = audit.WithActor(ctx, *verification.User)

	hash, err := util.HashPassword(password)
	if err != nil {
		return err
	}

	err = s.Repo.UseEmailVerification(ctx, verification, hash, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidEmailVerification
	}
	if err != nil {
		return fmt.Errorf("verify email: %w", err)
	}

	cache.Changed(ctx, cache.User(verification.UserUUID))
	return nil
}

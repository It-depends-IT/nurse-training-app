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
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	passwordResetTTL = time.Hour

	passwordResetCooldown = time.Minute
	publishTimeout        = 5 * time.Second
)

var (
	ErrInvalidPasswordReset = errors.New("invalid or expired password reset token")
	ErrPasswordMismatch     = errors.New("password and password confirmation do not match")
)

type PasswordResetPublisher interface {
	PublishPasswordReset(ctx context.Context, message queue.PasswordResetMessage) error
}

type PasswordResetService struct {
	Repo           *repositories.PasswordResetRepository
	Users          *repositories.UserRepository
	Publisher      PasswordResetPublisher
	AllowedOrigins []string
	Logger         *slog.Logger
}

func NewPasswordResetService(
	repo *repositories.PasswordResetRepository,
	users *repositories.UserRepository,
	publisher PasswordResetPublisher,
	allowedOrigins []string,
	logger *slog.Logger,
) *PasswordResetService {
	return &PasswordResetService{
		Repo:           repo,
		Users:          users,
		Publisher:      publisher,
		AllowedOrigins: allowedOrigins,
		Logger:         logger,
	}
}

func (s *PasswordResetService) ForgotPassword(ctx context.Context, email string, origin string) error {
	user, err := s.Users.GetUserByEmail(normalizeEmail(email))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	if user.Status == enums.UserStatusInactive {
		return nil
	}

	now := time.Now().UTC()

	recent, err := s.Repo.HasPasswordResetSince(ctx, user.UUID, now.Add(-passwordResetCooldown))
	if err != nil {
		return fmt.Errorf("check recent password resets: %w", err)
	}
	if recent {
		return nil
	}

	reset := models.PasswordReset{
		UUID:      uuid.New(),
		UserUUID:  user.UUID,
		Origin:    allowedOrigin(s.AllowedOrigins, origin),
		ExpiresAt: now.Add(passwordResetTTL),
		CreatedAt: now,
	}
	if err := s.Repo.CreatePasswordReset(ctx, &reset); err != nil {
		return fmt.Errorf("create password reset: %w", err)
	}

	publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()

	err = s.Publisher.PublishPasswordReset(publishCtx, queue.PasswordResetMessage{
		PasswordResetUUID: reset.UUID,
	})
	if err != nil {
		s.Logger.Warn("failed to queue password reset, deferred to the reconciler",
			"password_reset_uuid", reset.UUID, "error", err)
		return nil
	}

	if err := s.Repo.MarkPasswordResetQueued(publishCtx, reset.UUID, time.Now().UTC()); err != nil {
		s.Logger.Warn("failed to mark password reset as queued", "password_reset_uuid", reset.UUID, "error", err)
	}

	return nil
}

func allowedOrigin(allowedOrigins []string, origin string) *string {
	if !slices.Contains(allowedOrigins, origin) {
		return nil
	}
	return &origin
}

func (s *PasswordResetService) ResetPassword(ctx context.Context, token, newPassword, confirmation string) error {
	if newPassword != confirmation {
		return ErrPasswordMismatch
	}

	now := time.Now().UTC()

	reset, err := s.Repo.GetValidPasswordReset(ctx, util.HashOneTimeToken(token), now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidPasswordReset
	}
	if err != nil {
		return err
	}

	if reset.User != nil {
		ctx = audit.WithActor(ctx, *reset.User)
	}

	hash, err := util.HashPassword(newPassword)
	if err != nil {
		return err
	}

	err = s.Repo.UsePasswordReset(ctx, reset, hash, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidPasswordReset
	}
	if err != nil {
		return fmt.Errorf("reset password: %w", err)
	}

	cache.Changed(ctx, cache.User(reset.UserUUID))
	return nil
}

package services

import (
	"backend/auth/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/queue"
	"backend/shared/util"
	"context"
	"errors"
	"fmt"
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
}

func NewPasswordResetService(
	repo *repositories.PasswordResetRepository,
	users *repositories.UserRepository,
	publisher PasswordResetPublisher,
	allowedOrigins []string,
) *PasswordResetService {
	return &PasswordResetService{
		Repo:           repo,
		Users:          users,
		Publisher:      publisher,
		AllowedOrigins: allowedOrigins,
	}
}

func (s *PasswordResetService) ForgotPassword(email string, origin string) error {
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

	recent, err := s.Repo.HasPasswordResetSince(user.UUID, now.Add(-passwordResetCooldown))
	if err != nil {
		return fmt.Errorf("check recent password resets: %w", err)
	}
	if recent {
		return nil
	}

	reset := models.PasswordReset{
		UUID:      uuid.New(),
		UserUUID:  user.UUID,
		Origin:    s.allowedOrigin(origin),
		ExpiresAt: now.Add(passwordResetTTL),
		Created:   now,
	}
	if err := s.Repo.CreatePasswordReset(&reset); err != nil {
		return fmt.Errorf("create password reset: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()

	err = s.Publisher.PublishPasswordReset(ctx, queue.PasswordResetMessage{
		PasswordResetUUID: reset.UUID,
	})
	if err != nil {
		return fmt.Errorf("queue password reset %s: %w", reset.UUID, err)
	}

	return nil
}

func (s *PasswordResetService) allowedOrigin(origin string) *string {
	if !slices.Contains(s.AllowedOrigins, origin) {
		return nil
	}
	return &origin
}

func (s *PasswordResetService) ResetPassword(token, newPassword, confirmation string) error {
	if newPassword != confirmation {
		return ErrPasswordMismatch
	}

	now := time.Now().UTC()

	reset, err := s.Repo.GetValidPasswordReset(util.HashPasswordResetToken(token), now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidPasswordReset
	}
	if err != nil {
		return err
	}

	hash, err := util.HashPassword(newPassword)
	if err != nil {
		return err
	}

	err = s.Repo.UsePasswordReset(reset, hash, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidPasswordReset
	}
	if err != nil {
		return fmt.Errorf("reset password: %w", err)
	}

	return nil
}

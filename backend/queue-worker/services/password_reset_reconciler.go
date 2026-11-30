package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/queue"
	"context"
	"time"
)

const (
	passwordResetGrace        = time.Minute
	passwordResetRequeueAfter = 15 * time.Minute
)

type PasswordResetPublisher interface {
	PublishPasswordReset(ctx context.Context, message queue.PasswordResetMessage) error
}

type PasswordResetOutbox struct {
	Repo      *repositories.PasswordResetRepository
	Publisher PasswordResetPublisher
}

func (o PasswordResetOutbox) Pending(ctx context.Context, now time.Time, limit int) ([]models.PasswordReset, error) {
	return o.Repo.GetPendingPasswordResets(ctx, now, now.Add(-passwordResetGrace), now.Add(-passwordResetRequeueAfter), limit)
}

func (o PasswordResetOutbox) Claim(ctx context.Context, reset models.PasswordReset, now time.Time) (bool, error) {
	return o.Repo.ClaimPasswordReset(ctx, reset, now)
}

func (o PasswordResetOutbox) Release(ctx context.Context, reset models.PasswordReset, claimedAt time.Time) error {
	return o.Repo.ReleasePasswordReset(ctx, reset, claimedAt)
}

func (o PasswordResetOutbox) Publish(ctx context.Context, reset models.PasswordReset) error {
	return o.Publisher.PublishPasswordReset(ctx, queue.PasswordResetMessage{PasswordResetUUID: reset.UUID})
}

func (o PasswordResetOutbox) ID(reset models.PasswordReset) string {
	return reset.UUID.String()
}

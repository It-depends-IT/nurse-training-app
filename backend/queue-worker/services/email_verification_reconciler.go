package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/queue"
	"context"
	"time"
)

const (
	emailVerificationGrace        = time.Minute
	emailVerificationRequeueAfter = 15 * time.Minute
)

type EmailVerificationPublisher interface {
	PublishEmailVerification(ctx context.Context, message queue.EmailVerificationMessage) error
}

type EmailVerificationOutbox struct {
	Repo      *repositories.EmailVerificationRepository
	Publisher EmailVerificationPublisher
}

func (o EmailVerificationOutbox) Pending(ctx context.Context, now time.Time, limit int) ([]models.EmailVerification, error) {
	return o.Repo.GetPendingEmailVerifications(ctx, now, now.Add(-emailVerificationGrace), now.Add(-emailVerificationRequeueAfter), limit)
}

func (o EmailVerificationOutbox) Claim(ctx context.Context, verification models.EmailVerification, now time.Time) (bool, error) {
	return o.Repo.ClaimEmailVerification(ctx, verification, now)
}

func (o EmailVerificationOutbox) Release(ctx context.Context, verification models.EmailVerification, claimedAt time.Time) error {
	return o.Repo.ReleaseEmailVerification(ctx, verification, claimedAt)
}

func (o EmailVerificationOutbox) Publish(ctx context.Context, verification models.EmailVerification) error {
	return o.Publisher.PublishEmailVerification(ctx, queue.EmailVerificationMessage{EmailVerificationUUID: verification.UUID})
}

func (o EmailVerificationOutbox) ID(verification models.EmailVerification) string {
	return verification.UUID.String()
}

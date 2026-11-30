package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/queue"
	"context"
	"time"
)

const (
	certificateGrace        = 2 * time.Minute
	certificateRequeueAfter = time.Hour
	certificateMaxAge       = 7 * 24 * time.Hour
)

type CertificatePublisher interface {
	PublishCertificate(ctx context.Context, message queue.CertificateMessage) error
}

// CertificateOutbox lets the reconciler re-queue certificates that were never emailed.
type CertificateOutbox struct {
	Repo      *repositories.CertificateRepository
	Publisher CertificatePublisher
}

func (o CertificateOutbox) Pending(ctx context.Context, now time.Time, limit int) ([]models.ModuleCertificate, error) {
	return o.Repo.GetPendingCertificates(ctx,
		now.Add(-certificateMaxAge), now.Add(-certificateGrace), now.Add(-certificateRequeueAfter), limit)
}

func (o CertificateOutbox) Claim(ctx context.Context, certificate models.ModuleCertificate, now time.Time) (bool, error) {
	return o.Repo.ClaimCertificate(ctx, certificate, now)
}

func (o CertificateOutbox) Release(ctx context.Context, certificate models.ModuleCertificate, claimedAt time.Time) error {
	return o.Repo.ReleaseCertificate(ctx, certificate, claimedAt)
}

func (o CertificateOutbox) Publish(ctx context.Context, certificate models.ModuleCertificate) error {
	return o.Publisher.PublishCertificate(ctx, queue.CertificateMessage{
		CertificateUUID: certificate.UUID,
		UserUUID:        certificate.UserUUID,
		ModuleUUID:      certificate.ModuleUUID,
	})
}

func (o CertificateOutbox) ID(certificate models.ModuleCertificate) string {
	return certificate.UUID.String()
}

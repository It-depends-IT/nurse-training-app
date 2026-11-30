package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/queue"
	"backend/shared/resilience"
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	reconcileInterval = time.Minute
	reconcileGrace    = 2 * time.Minute
	requeueAfter      = time.Hour
	reconcileMaxAge   = 7 * 24 * time.Hour
	reconcileBatch    = 100
)

type CertificatePublisher interface {
	PublishCertificate(ctx context.Context, message queue.CertificateMessage) error
}

type CertificateReconciler struct {
	Repo      *repositories.CertificateRepository
	Publisher CertificatePublisher
	Logger    *slog.Logger
}

func NewCertificateReconciler(
	repo *repositories.CertificateRepository,
	publisher CertificatePublisher,
	logger *slog.Logger,
) *CertificateReconciler {
	return &CertificateReconciler{
		Repo:      repo,
		Publisher: publisher,
		Logger:    logger.With("component", "certificate-reconciler"),
	}
}

// Run sweeps for pending certificates until ctx is cancelled.
func (r *CertificateReconciler) Run(ctx context.Context) {
	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()

	for {
		queued, err := r.Sweep(ctx)
		if err != nil && ctx.Err() == nil {
			r.Logger.Warn("reconciling certificates failed, retrying next sweep", "error", err, "queued", queued)
		} else if queued > 0 {
			r.Logger.Info("queued pending certificates", "count", queued)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sweep queues one batch of pending certificates and returns how many it queued.
func (r *CertificateReconciler) Sweep(ctx context.Context) (int, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)

	certificates, err := r.Repo.GetPendingCertificates(ctx,
		now.Add(-reconcileMaxAge), now.Add(-reconcileGrace), now.Add(-requeueAfter), reconcileBatch)
	if err != nil {
		return 0, err
	}

	queued := 0
	for _, certificate := range certificates {
		claimed, err := r.Repo.ClaimCertificate(ctx, certificate, now)
		if err != nil {
			return queued, err
		}
		if !claimed {
			continue // queued by the API service or another worker meanwhile
		}

		err = r.Publisher.PublishCertificate(ctx, queue.CertificateMessage{
			CertificateUUID: certificate.UUID,
			UserUUID:        certificate.UserUUID,
			ModuleUUID:      certificate.ModuleUUID,
		})
		if err != nil {
			if releaseErr := r.Repo.ReleaseCertificate(ctx, certificate, now); releaseErr != nil {
				err = errors.Join(err, releaseErr)
			}
			if errors.Is(err, resilience.ErrUnavailable) {
				return queued, err // no point trying the rest of the batch
			}
			r.Logger.Warn("failed to queue certificate", "certificate_uuid", certificate.UUID, "error", err)
			continue
		}

		queued++
	}

	return queued, nil
}

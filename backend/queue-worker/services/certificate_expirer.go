package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/audit"
	"backend/shared/cache"
	"backend/shared/resilience"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

const (
	certificateExpiryInterval = time.Minute
	certificateExpiryBatch    = 500
)

type CertificateExpirer struct {
	Repo   *repositories.UserCaseProgressRepository
	Cache  *cache.Cache
	Logger *slog.Logger
	db     *resilience.Guard
}

func NewCertificateExpirer(
	repo *repositories.UserCaseProgressRepository,
	shared *cache.Cache,
	db *resilience.Guard,
	logger *slog.Logger,
) *CertificateExpirer {
	return &CertificateExpirer{
		Repo:   repo,
		Cache:  shared,
		Logger: logger.With("component", "certificate-expirer"),
		db:     db,
	}
}

func (s *CertificateExpirer) Run(ctx context.Context) {
	ticker := time.NewTicker(certificateExpiryInterval)
	defer ticker.Stop()

	for {
		reset, err := s.Expire(ctx, time.Now().UTC())
		if err != nil && ctx.Err() == nil {
			s.Logger.Warn("resetting cases of expired certificates failed, retrying next run", "error", err, "reset", reset)
		} else if reset > 0 {
			s.Logger.Info("reset cases of expired certificates", "count", reset)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *CertificateExpirer) Expire(ctx context.Context, now time.Time) (int, error) {
	ctx = audit.WithRequest(ctx, "ExpireCertificates", "", "")

	total := 0
	for {
		userIds, err := resilience.Get(ctx, s.db, func(ctx context.Context) ([]uuid.UUID, error) {
			return s.Repo.ResetExpiredProgress(ctx, now, certificateExpiryBatch)
		})
		if err != nil {
			return total, fmt.Errorf("reset expired progress: %w", err)
		}
		if len(userIds) == 0 {
			return total, nil
		}
		total += len(userIds)

		namespaces := []string{cache.Activity}
		seen := map[uuid.UUID]bool{}
		for _, userId := range userIds {
			if !seen[userId] {
				seen[userId] = true
				namespaces = append(namespaces, cache.User(userId))
			}
		}
		s.Cache.Bump(ctx, namespaces...)

		if len(userIds) < certificateExpiryBatch {
			return total, nil
		}
	}
}

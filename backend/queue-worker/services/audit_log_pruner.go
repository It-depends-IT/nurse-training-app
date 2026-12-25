package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/resilience"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	auditLogPruneInterval = time.Hour
	auditLogPruneBatch    = 5000
)

type AuditLogPruner struct {
	Repo            *repositories.AuditLogRepository
	RetentionMonths int
	Logger          *slog.Logger
	db              *resilience.Guard
}

func NewAuditLogPruner(
	repo *repositories.AuditLogRepository,
	retentionMonths int,
	db *resilience.Guard,
	logger *slog.Logger,
) *AuditLogPruner {
	return &AuditLogPruner{
		Repo:            repo,
		RetentionMonths: retentionMonths,
		Logger:          logger.With("component", "audit-log-pruner"),
		db:              db,
	}
}

func (s *AuditLogPruner) Run(ctx context.Context) {
	if s.RetentionMonths == 0 {
		s.Logger.Info("audit logs are kept forever, AUDIT_LOG_RETENTION_MONTHS is not set")
		return
	}

	ticker := time.NewTicker(auditLogPruneInterval)
	defer ticker.Stop()

	for {
		deleted, err := s.Prune(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Warn("pruning audit logs failed, retrying next run", "error", err, "deleted", deleted)
		} else if deleted > 0 {
			s.Logger.Info("pruned audit logs", "deleted", deleted, "retention_months", s.RetentionMonths)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *AuditLogPruner) Prune(ctx context.Context) (int64, error) {
	var total int64
	for {
		deleted, err := resilience.Get(ctx, s.db, func(ctx context.Context) (int64, error) {
			return s.Repo.PruneAuditLogs(ctx, s.RetentionMonths, auditLogPruneBatch)
		})
		if err != nil {
			return total, fmt.Errorf("prune audit logs: %w", err)
		}
		total += deleted

		if deleted < auditLogPruneBatch {
			return total, nil
		}
	}
}

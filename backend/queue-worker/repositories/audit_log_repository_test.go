package repositories

import (
	"context"
	"testing"
)

// The check comes before the database is used, so there is nothing to connect to.
func TestPruneAuditLogsKeepsAtLeastAMonth(t *testing.T) {
	repo := NewAuditLogRepository(nil)
	for _, months := range []int{0, -1} {
		if _, err := repo.PruneAuditLogs(context.Background(), months, 1); err == nil {
			t.Errorf("a retention of %d months must be refused", months)
		}
	}
}

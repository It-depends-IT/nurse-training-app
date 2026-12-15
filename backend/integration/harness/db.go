package harness

import (
	"context"
	"testing"
	"time"
)

func (e *Env) Exec(t testing.TB, sql string, args ...any) int64 {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	tag, err := e.DB.Exec(ctx, sql, args...)
	if err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
	return tag.RowsAffected()
}

func (e *Env) QueryRow(t testing.TB, sql string, args []any, dest ...any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := e.DB.QueryRow(ctx, sql, args...).Scan(dest...); err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}
}

func (e *Env) Count(t testing.TB, sql string, args ...any) int {
	t.Helper()
	var count int
	e.QueryRow(t, sql, args, &count)
	return count
}

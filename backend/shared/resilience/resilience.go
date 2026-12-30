package resilience

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"github.com/failsafe-go/failsafe-go/retrypolicy"
	"github.com/failsafe-go/failsafe-go/timeout"
)

var ErrUnavailable = errors.New("dependency unavailable")
var ErrTimeout = timeout.ErrExceeded

type Options struct {
	Timeout          time.Duration
	MaxRetries       int
	Backoff          time.Duration
	MaxBackoff       time.Duration
	FailureThreshold uint
	OpenDelay        time.Duration

	IsFailure   func(err error) bool
	IsRetryable func(err error) bool
}

type Guard struct {
	name     string
	breaker  circuitbreaker.CircuitBreaker[any]
	executor failsafe.Executor[any]
}

func NewGuard(name string, logger *slog.Logger, opts Options) *Guard {
	logger = logger.With("dependency", name)

	isFailure := opts.IsFailure
	if isFailure == nil {
		isFailure = func(error) bool { return true }
	}
	isRetryable := opts.IsRetryable
	if isRetryable == nil {
		isRetryable = isFailure
	}

	failed := func(err error) bool {
		return err != nil && !errors.Is(err, context.Canceled) && isFailure(err)
	}

	var policies []failsafe.Policy[any]
	guard := &Guard{name: name}
	initCalls(name)

	if opts.MaxRetries > 0 {
		builder := retrypolicy.NewBuilder[any]().
			HandleIf(func(_ any, err error) bool { return failed(err) && isRetryable(err) }).
			AbortOnErrors(circuitbreaker.ErrOpen, context.Canceled, context.DeadlineExceeded).
			WithMaxRetries(opts.MaxRetries).
			ReturnLastFailure().
			OnRetryScheduled(func(e failsafe.ExecutionScheduledEvent[any]) {
				logger.Warn("call failed, retrying", "attempt", e.Attempts(), "delay", e.Delay, "error", e.LastError())
			})
		if opts.Backoff > 0 {
			builder = builder.WithBackoff(opts.Backoff, max(opts.MaxBackoff, opts.Backoff)).WithJitterFactor(0.2)
		}
		policies = append(policies, builder.Build())
	}

	if opts.FailureThreshold > 0 {
		guard.breaker = circuitbreaker.NewBuilder[any]().
			HandleIf(func(_ any, err error) bool { return failed(err) }).
			WithFailureThreshold(opts.FailureThreshold).
			WithSuccessThreshold(1).
			WithDelay(opts.OpenDelay).
			OnOpen(func(circuitbreaker.StateChangedEvent) {
				setBreakerState(name, stateOpen, "open")
				logger.Error("circuit breaker opened, failing fast", "retry_in", opts.OpenDelay)
			}).
			OnHalfOpen(func(circuitbreaker.StateChangedEvent) {
				setBreakerState(name, stateHalfOpen, "half_open")
				logger.Info("circuit breaker half-open, trying a call")
			}).
			OnClose(func(circuitbreaker.StateChangedEvent) {
				setBreakerState(name, stateClosed, "closed")
				logger.Info("circuit breaker closed, dependency recovered")
			}).
			Build()
		policies = append(policies, guard.breaker)
		initBreaker(name)
	}

	if opts.Timeout > 0 {
		policies = append(policies, timeout.New[any](opts.Timeout))
	}

	guard.executor = failsafe.With(policies...)
	return guard
}

func (g *Guard) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	started := time.Now()
	err := g.executor.WithContext(ctx).RunWithExecution(func(exec failsafe.Execution[any]) error {
		return fn(exec.Context())
	})
	observeCall(g.name, started, err)
	if errors.Is(err, circuitbreaker.ErrOpen) {
		return fmt.Errorf("%s: %w", g.name, ErrUnavailable)
	}
	return err
}

func Get[T any](ctx context.Context, g *Guard, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T
	err := g.Run(ctx, func(ctx context.Context) error {
		var err error
		result, err = fn(ctx)
		return err
	})
	return result, err
}

func (g *Guard) Available() bool {
	return g.breaker == nil || !g.breaker.IsOpen()
}

func (g *Guard) WaitUntilAvailable(ctx context.Context) error {
	if g.breaker == nil || !g.breaker.IsOpen() {
		return nil
	}

	timer := time.NewTimer(g.breaker.RemainingDelay())
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func RetryStartup(ctx context.Context, logger *slog.Logger, what string, maxDuration time.Duration, fn func(ctx context.Context) error) error {
	policy := retrypolicy.NewBuilder[any]().
		AbortOnErrors(context.Canceled).
		WithMaxRetries(-1).
		WithMaxDuration(maxDuration).
		WithBackoff(500*time.Millisecond, 15*time.Second).
		WithJitterFactor(0.2).
		ReturnLastFailure().
		OnRetryScheduled(func(e failsafe.ExecutionScheduledEvent[any]) {
			logger.Warn("dependency not ready, retrying", "dependency", what, "attempt", e.Attempts(), "delay", e.Delay, "error", e.LastError())
		}).
		Build()

	return failsafe.With[any](policy).WithContext(ctx).RunWithExecution(func(exec failsafe.Execution[any]) error {
		return fn(exec.Context())
	})
}

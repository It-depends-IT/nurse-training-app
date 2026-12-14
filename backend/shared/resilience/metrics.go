package resilience

import (
	"context"
	"errors"
	"time"

	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	stateClosed   = 0
	stateHalfOpen = 1
	stateOpen     = 2
)

var (
	breakerState = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "nta_circuit_breaker_state",
		Help: "State of the circuit breaker in front of a dependency: 0 closed, 1 half-open, 2 open (calls fail fast).",
	}, []string{"dependency"})

	breakerTransitions = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_circuit_breaker_transitions_total",
		Help: "Circuit breaker state changes, by the state it changed to.",
	}, []string{"dependency", "state"})

	dependencyCalls = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_dependency_calls_total",
		Help: "Calls made through a resilience guard. result is ok, error, timeout, canceled or rejected (circuit open).",
	}, []string{"dependency", "result"})

	dependencyDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "nta_dependency_call_duration_seconds",
		Help:    "Time spent in calls through a resilience guard, retries included. Calls rejected by an open circuit are not observed.",
		Buckets: []float64{.0005, .001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
	}, []string{"dependency"})
)

func initCalls(dependency string) {
	for _, result := range []string{"ok", "error", "timeout", "canceled", "rejected"} {
		dependencyCalls.WithLabelValues(dependency, result)
	}
}

func initBreaker(dependency string) {
	breakerState.WithLabelValues(dependency).Set(stateClosed)
	for _, state := range []string{"open", "half_open", "closed"} {
		breakerTransitions.WithLabelValues(dependency, state)
	}
}

func setBreakerState(dependency string, state float64, name string) {
	breakerState.WithLabelValues(dependency).Set(state)
	if name != "" {
		breakerTransitions.WithLabelValues(dependency, name).Inc()
	}
}

func observeCall(dependency string, started time.Time, err error) {
	result := "ok"
	switch {
	case err == nil:
	case errors.Is(err, circuitbreaker.ErrOpen):
		dependencyCalls.WithLabelValues(dependency, "rejected").Inc()
		return
	case errors.Is(err, ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		result = "timeout"
	case errors.Is(err, context.Canceled):
		result = "canceled"
	default:
		result = "error"
	}
	dependencyCalls.WithLabelValues(dependency, result).Inc()
	dependencyDuration.WithLabelValues(dependency).Observe(time.Since(started).Seconds())
}

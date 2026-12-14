package cache

import (
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Result is the outcome of a cache lookup.
type Result string

const (
	// Hit: the entry was found and its namespace versions are current.
	Hit Result = "hit"
	// Miss: there was no usable entry. The caller loads the value and stores it.
	Miss Result = "miss"
	// Stale: an entry was found, but a namespace it depends on was invalidated since.
	Stale Result = "stale"
	// Bypass: the cache could not be asked, so the caller reads from the database
	// and does not store the result. The reason is counted in nta_cache_bypasses_total.
	Bypass Result = "bypass"
)

// Reasons for a bypass.
const (
	// BypassDisabled: VALKEY_URL is not set.
	BypassDisabled = "disabled"
	// BypassUnavailable: the circuit breaker in front of valkey is open.
	BypassUnavailable = "unavailable"
	// BypassTimeout: valkey did not answer in time.
	BypassTimeout = "timeout"
	// BypassCanceled: the request was canceled while valkey was asked.
	BypassCanceled = "canceled"
	// BypassError: valkey returned an error or a reply that could not be read.
	BypassError = "error"
	// BypassRecovering: valkey came back after an outage, so everything cached
	// before it may be stale and is invalidated first.
	BypassRecovering = "recovering"
	// BypassAnonymous: a cacheable response was requested without a session.
	BypassAnonymous = "anonymous"
)

var (
	enabledGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "nta_cache_enabled",
		Help: "1 when VALKEY_URL is configured, 0 when caching is off.",
	})

	lookups = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_cache_lookups_total",
		Help: "Cache lookups by kind of entry (the key prefix) and result: hit, miss, stale or bypass.",
	}, []string{"kind", "result"})

	bypasses = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_cache_bypasses_total",
		Help: "Lookups that skipped the cache and went to the database, by kind and reason.",
	}, []string{"kind", "reason"})

	loads = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_cache_loads_total",
		Help: "Values loaded from the source after a miss, stale entry or bypass. result is loaded, error, or shared when the caller waited on a load another request had started.",
	}, []string{"kind", "result"})

	loadDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "nta_cache_load_duration_seconds",
		Help:    "Time spent loading a value from the source after a miss, stale entry or bypass.",
		Buckets: []float64{.001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"kind"})

	writes = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_cache_writes_total",
		Help: "Attempts to store an entry, by kind and result: stored, error, unavailable or skipped (the lookup was bypassed, so there was no version stamp).",
	}, []string{"kind", "result"})

	invalidations = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_cache_invalidations_total",
		Help: "Namespace version bumps, by cache namespace (per-user namespaces are counted as \"user\") and result: ok or failed.",
	}, []string{"cache_namespace", "result"})

	deletes = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_cache_deletes_total",
		Help: "Entries deleted directly, by kind and result: ok or failed.",
	}, []string{"kind", "result"})

	fullInvalidations = promauto.NewCounter(prometheus.CounterOpts{
		Name: "nta_cache_full_invalidations_total",
		Help: "Times every namespace was invalidated because valkey came back after an invalidation was missed.",
	})
)

// kindOf returns the prefix of a key ("session" for "session:<id>"), which
// is a fixed set chosen by the code and safe to use as a label.
func kindOf(key string) string {
	kind, _, found := strings.Cut(key, ":")
	if !found || kind == "" {
		return "other"
	}
	return kind
}

func namespaceLabel(namespace string) string {
	if strings.HasPrefix(namespace, "user:") {
		return "user"
	}
	return namespace
}

var (
	results = []Result{Hit, Miss, Stale, Bypass}
	reasons = []string{BypassDisabled, BypassUnavailable, BypassTimeout, BypassCanceled,
		BypassError, BypassRecovering, BypassAnonymous}
	seenKinds sync.Map
)

// initKind creates every series of a kind at 0 the first time it is used.
// A counter that first shows up with a value above 0 has no earlier sample,
// so rate() and increase() would miss that first jump: the first bypass of an
// outage would never show on a dashboard.
// InitKind creates the series of the given kinds at 0. Call it at startup for
// every kind a service uses, so even a lookup during an outage at startup counts.
func InitKind(kinds ...string) {
	for _, kind := range kinds {
		initKind(kind)
	}
}

func initKind(kind string) {
	if _, seen := seenKinds.LoadOrStore(kind, struct{}{}); seen {
		return
	}
	for _, result := range results {
		lookups.WithLabelValues(kind, string(result))
	}
	for _, reason := range reasons {
		bypasses.WithLabelValues(kind, reason)
	}
	for _, result := range []string{"loaded", "shared", "error"} {
		loads.WithLabelValues(kind, result)
	}
	for _, result := range []string{"stored", "skipped", "unavailable", "error"} {
		writes.WithLabelValues(kind, result)
	}
}

func recordLookup(kind string, result Result) {
	initKind(kind)
	lookups.WithLabelValues(kind, string(result)).Inc()
}

func recordBypass(kind, reason string) {
	recordLookup(kind, Bypass)
	bypasses.WithLabelValues(kind, reason).Inc()
}

// RecordBypass counts a lookup of the given kind that skipped the cache
// before it reached Get, such as a request without a session.
func RecordBypass(kind, reason string) {
	recordBypass(kind, reason)
}

// Results lists every lookup result, for callers that keep their own counters.
func Results() []Result {
	return append([]Result(nil), results...)
}

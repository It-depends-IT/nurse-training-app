package cache

import (
	"backend/shared/resilience"
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"
	"golang.org/x/sync/singleflight"
)

const (
	Org      = "org"
	Users    = "users"
	Accounts = "accounts"
	Content  = "content"
	Progress = "progress"
	Activity = "activity"
)

var Global = []string{Org, Users, Accounts, Content, Progress, Activity}

func User(id uuid.UUID) string {
	return "user:" + id.String()
}

type changesKey struct{}

type changes struct {
	mu         sync.Mutex
	namespaces []string
}

func TrackChanges(ctx context.Context) (context.Context, func() []string) {
	tracked := &changes{}
	return context.WithValue(ctx, changesKey{}, tracked), func() []string {
		tracked.mu.Lock()
		defer tracked.mu.Unlock()
		return slices.Clone(tracked.namespaces)
	}
}

func Changed(ctx context.Context, namespaces ...string) {
	tracked, ok := ctx.Value(changesKey{}).(*changes)
	if !ok {
		return
	}
	tracked.mu.Lock()
	defer tracked.mu.Unlock()
	for _, ns := range namespaces {
		if !slices.Contains(tracked.namespaces, ns) {
			tracked.namespaces = append(tracked.namespaces, ns)
		}
	}
}

const (
	keyPrefix     = "nta:"
	versionPrefix = keyPrefix + "version:"
)

var guardPolicy = resilience.Options{
	Timeout:          250 * time.Millisecond,
	FailureThreshold: 5,
	OpenDelay:        10 * time.Second,
}

type Cache struct {
	client valkey.Client
	guard  *resilience.Guard
	group  singleflight.Group
	logger *slog.Logger
	missed atomic.Bool
}

func New(url string, logger *slog.Logger) (*Cache, error) {
	if url == "" {
		enabledGauge.Set(0)
		logger.Info("valkey is not configured, caching is off")
		return nil, nil
	}

	opt, err := valkey.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse VALKEY_URL: %w", err)
	}
	opt.ForceSingleClient = true
	opt.DisableCache = true

	client, err := valkey.NewClient(opt)
	if client == nil {
		return nil, fmt.Errorf("create valkey client: %w", err)
	}
	if err != nil {
		logger.Warn("valkey unavailable, reading from the database until it is back", "error", err)
	} else {
		logger.Info("valkey connection established")
	}

	enabledGauge.Set(1)
	for _, ns := range append(Global, "user") {
		for _, result := range []string{"ok", "failed"} {
			invalidations.WithLabelValues(ns, result)
		}
	}
	return &Cache{
		client: client,
		guard:  resilience.NewGuard("valkey", logger, guardPolicy),
		logger: logger.With("component", "cache"),
	}, nil
}

func (c *Cache) Enabled() bool {
	return c != nil && c.client != nil
}

func (c *Cache) Close() {
	if c.Enabled() {
		c.client.Close()
	}
}

func (c *Cache) Bump(ctx context.Context, namespaces ...string) {
	if !c.Enabled() || len(namespaces) == 0 {
		return
	}

	err := c.guard.Run(ctx, func(ctx context.Context) error {
		cmds := make(valkey.Commands, len(namespaces))
		for i, ns := range namespaces {
			cmds[i] = c.client.B().Incr().Key(versionPrefix + ns).Build()
		}
		for _, res := range c.client.DoMulti(ctx, cmds...) {
			if err := res.Error(); err != nil {
				return err
			}
		}
		return nil
	})
	result := "ok"
	if err != nil {
		result = "failed"
	}
	for _, ns := range namespaces {
		invalidations.WithLabelValues(namespaceLabel(ns), result).Inc()
	}
	if err != nil {
		c.invalidationFailed(err, "failed to invalidate cache", "namespaces", namespaces)
		return
	}
	c.recover(ctx)
}

func (c *Cache) Delete(ctx context.Context, keys ...string) {
	if !c.Enabled() || len(keys) == 0 {
		return
	}

	full := make([]string, len(keys))
	for i, key := range keys {
		full[i] = keyPrefix + key
	}
	err := c.guard.Run(ctx, func(ctx context.Context) error {
		return c.client.Do(ctx, c.client.B().Del().Key(full...).Build()).Error()
	})
	result := "ok"
	if err != nil {
		result = "failed"
	}
	for _, key := range keys {
		deletes.WithLabelValues(kindOf(key), result).Inc()
	}
	if err != nil {
		c.invalidationFailed(err, "failed to delete cache entries", "keys", keys)
		return
	}
	c.recover(ctx)
}

func (c *Cache) invalidationFailed(err error, msg string, args ...any) {
	if !c.missed.Swap(true) || !errors.Is(err, resilience.ErrUnavailable) {
		c.logger.Warn(msg+", invalidating everything once valkey is back", append(args, "error", err)...)
	}
}

func (c *Cache) recover(ctx context.Context) bool {
	if !c.missed.CompareAndSwap(true, false) {
		return false
	}
	c.logger.Info("valkey is back, invalidating everything cached")
	fullInvalidations.Inc()
	c.Bump(ctx, Global...)
	return true
}

type Stamp struct {
	versions []int64
	valid    bool
}

type entry[T any] struct {
	Versions []int64
	Value    T
}

func Get[T any](ctx context.Context, c *Cache, key string, namespaces []string) (T, Stamp, bool) {
	value, stamp, result := Lookup[T](ctx, c, key, namespaces)
	return value, stamp, result == Hit
}

func Lookup[T any](ctx context.Context, c *Cache, key string, namespaces []string) (T, Stamp, Result) {
	kind := kindOf(key)
	value, stamp, result, reason := lookup[T](ctx, c, key, namespaces)
	if result == Bypass {
		recordBypass(kind, reason)
	} else {
		recordLookup(kind, result)
	}
	return value, stamp, result
}

func lookup[T any](ctx context.Context, c *Cache, key string, namespaces []string) (T, Stamp, Result, string) {
	var zero T
	if !c.Enabled() {
		return zero, Stamp{}, Bypass, BypassDisabled
	}

	keys := make([]string, 0, 1+len(namespaces))
	keys = append(keys, keyPrefix+key)
	for _, ns := range namespaces {
		keys = append(keys, versionPrefix+ns)
	}

	var values []valkey.ValkeyMessage
	err := c.guard.Run(ctx, func(ctx context.Context) error {
		var err error
		values, err = c.client.Do(ctx, c.client.B().Mget().Key(keys...).Build()).ToArray()
		return err
	})
	if err != nil || len(values) != len(keys) {
		if !errors.Is(err, resilience.ErrUnavailable) {
			c.logger.Warn("cache lookup failed, reading from the database", "key", key, "error", err)
		}
		return zero, Stamp{}, Bypass, bypassReason(err)
	}

	if c.recover(ctx) {
		return zero, Stamp{}, Bypass, BypassRecovering
	}

	stamp := Stamp{versions: make([]int64, len(namespaces)), valid: true}
	for i := range namespaces {
		version, err := values[i+1].AsInt64()
		if err != nil && !valkey.IsValkeyNil(err) {
			return zero, Stamp{}, Bypass, BypassError
		}
		stamp.versions[i] = version
	}

	raw, err := values[0].AsBytes()
	if err != nil {
		return zero, stamp, Miss, ""
	}
	var found entry[T]
	if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(&found); err != nil {
		// Written by another version of the code: treat it as missing.
		return zero, stamp, Miss, ""
	}
	if !sameVersions(found.Versions, stamp.versions) {
		return zero, stamp, Stale, ""
	}

	return found.Value, stamp, Hit, ""
}

func bypassReason(err error) string {
	switch {
	case errors.Is(err, resilience.ErrUnavailable):
		return BypassUnavailable
	case errors.Is(err, resilience.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return BypassTimeout
	case errors.Is(err, context.Canceled):
		return BypassCanceled
	default:
		return BypassError
	}
}

func Set[T any](ctx context.Context, c *Cache, key string, stamp Stamp, value T, ttl time.Duration) {
	if !c.Enabled() || ttl <= 0 {
		return
	}
	kind := kindOf(key)
	if !stamp.valid {
		writes.WithLabelValues(kind, "skipped").Inc()
		return
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(entry[T]{Versions: stamp.versions, Value: value}); err != nil {
		writes.WithLabelValues(kind, "error").Inc()
		c.logger.Error("failed to encode cache entry", "key", key, "error", err)
		return
	}

	err := c.guard.Run(ctx, func(ctx context.Context) error {
		cmd := c.client.B().Set().Key(keyPrefix + key).Value(valkey.BinaryString(buf.Bytes())).Px(ttl).Build()
		return c.client.Do(ctx, cmd).Error()
	})
	switch {
	case err == nil:
		writes.WithLabelValues(kind, "stored").Inc()
	case errors.Is(err, resilience.ErrUnavailable):
		writes.WithLabelValues(kind, "unavailable").Inc()
	default:
		writes.WithLabelValues(kind, "error").Inc()
		c.logger.Warn("failed to store cache entry", "key", key, "error", err)
	}
}

func Remember[T any](
	ctx context.Context, c *Cache, key string, namespaces []string, ttl time.Duration,
	load func() (T, error),
) (T, error) {
	kind := kindOf(key)
	if !c.Enabled() {
		recordBypass(kind, BypassDisabled)
		return timedLoad(kind, load)
	}

	value, stamp, result := Lookup[T](ctx, c, key, namespaces)
	if result == Hit {
		return value, nil
	}

	flight := key + "@" + stamp.String()
	ran := false
	shared, err, _ := c.group.Do(flight, func() (any, error) {
		ran = true
		value, err := timedLoad(kind, load)
		if err != nil {
			return nil, err
		}
		Set(ctx, c, key, stamp, value, ttl)
		return value, nil
	})
	if !ran {
		loads.WithLabelValues(kind, "shared").Inc()
	}
	if err != nil {
		var zero T
		return zero, err
	}
	return shared.(T), nil
}

func timedLoad[T any](kind string, load func() (T, error)) (T, error) {
	started := time.Now()
	value, err := load()
	loadDuration.WithLabelValues(kind).Observe(time.Since(started).Seconds())
	if err != nil {
		loads.WithLabelValues(kind, "error").Inc()
	} else {
		loads.WithLabelValues(kind, "loaded").Inc()
	}
	return value, err
}

func (s Stamp) String() string {
	parts := make([]string, len(s.versions))
	for i, v := range s.versions {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ".")
}

func sameVersions(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

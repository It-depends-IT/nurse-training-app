package cache

import (
	"backend/shared/resilience"
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"
	"golang.org/x/sync/singleflight"
)

const (
	Org      = "org"
	Users    = "users"
	Content  = "content"
	Progress = "progress"
	Activity = "activity"
)

var Global = []string{Org, Users, Content, Progress, Activity}

func User(id uuid.UUID) string {
	return "user:" + id.String()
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
	var zero T
	if !c.Enabled() {
		return zero, Stamp{}, false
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
		return zero, Stamp{}, false
	}

	if c.recover(ctx) {
		return zero, Stamp{}, false
	}

	stamp := Stamp{versions: make([]int64, len(namespaces)), valid: true}
	for i := range namespaces {
		version, err := values[i+1].AsInt64()
		if err != nil && !valkey.IsValkeyNil(err) {
			return zero, Stamp{}, false
		}
		stamp.versions[i] = version
	}

	raw, err := values[0].AsBytes()
	if err != nil {
		return zero, stamp, false
	}
	var found entry[T]
	if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(&found); err != nil {
		// Written by another version of the code: treat it as missing.
		return zero, stamp, false
	}
	if !sameVersions(found.Versions, stamp.versions) {
		return zero, stamp, false
	}

	return found.Value, stamp, true
}

func Set[T any](ctx context.Context, c *Cache, key string, stamp Stamp, value T, ttl time.Duration) {
	if !c.Enabled() || !stamp.valid || ttl <= 0 {
		return
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(entry[T]{Versions: stamp.versions, Value: value}); err != nil {
		c.logger.Error("failed to encode cache entry", "key", key, "error", err)
		return
	}

	err := c.guard.Run(ctx, func(ctx context.Context) error {
		cmd := c.client.B().Set().Key(keyPrefix + key).Value(valkey.BinaryString(buf.Bytes())).Px(ttl).Build()
		return c.client.Do(ctx, cmd).Error()
	})
	if err != nil && !errors.Is(err, resilience.ErrUnavailable) {
		c.logger.Warn("failed to store cache entry", "key", key, "error", err)
	}
}

func Remember[T any](
	ctx context.Context, c *Cache, key string, namespaces []string, ttl time.Duration,
	load func() (T, error),
) (T, error) {
	if !c.Enabled() {
		return load()
	}

	value, stamp, ok := Get[T](ctx, c, key, namespaces)
	if ok {
		return value, nil
	}

	flight := key + "@" + stamp.String()
	result, err, _ := c.group.Do(flight, func() (any, error) {
		value, err := load()
		if err != nil {
			return nil, err
		}
		Set(ctx, c, key, stamp, value, ttl)
		return value, nil
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return result.(T), nil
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

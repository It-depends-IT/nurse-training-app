package httpapi

import (
	"backend/shared/cache"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	responseTTL       = 5 * time.Minute
	maxCachedResponse = 1 << 20

	cacheHeader = "X-Cache"

	planMetadataKey  = "httpapi.cache"
	gatesMetadataKey = "httpapi.gates"

	responseKind = "response"
)

var (
	responseLookups = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_response_cache_requests_total",
		Help: "Requests to operations with a cached response, by operation and result: hit, miss, stale or bypass. Bypass reasons are in nta_cache_bypasses_total{kind=\"response\"}.",
	}, []string{"operation", "result"})

	responsesNotStored = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "nta_response_cache_not_stored_total",
		Help: "Responses that missed the cache and were not stored either, by operation and reason: status (not 200) or too_large.",
	}, []string{"operation", "reason"})
)

type ResponsePolicy struct {
	Namespaces []string
	PerUser    bool
}

type responsePlan struct {
	cache  *cache.Cache
	policy ResponsePolicy
	schema func() string
}

func CacheResponses(group *huma.Group, c *cache.Cache, policy func(op *huma.Operation) (ResponsePolicy, bool)) {
	if !c.Enabled() {
		return
	}
	cache.InitKind(responseKind)

	var schema string
	var once sync.Once
	schemaVersion := func() string {
		once.Do(func() {
			doc, _ := json.Marshal(group.OpenAPI())
			sum := sha256.Sum256(doc)
			schema = hex.EncodeToString(sum[:6])
		})
		return schema
	}

	group.UseSimpleModifier(func(op *huma.Operation) {
		if op.Method != http.MethodGet {
			return
		}
		p, ok := policy(op)
		if !ok {
			return
		}
		initOperation(op.OperationID)
		setMetadata(op, planMetadataKey, &responsePlan{cache: c, policy: p, schema: schemaVersion})
	})
}

func initOperation(operation string) {
	for _, result := range cache.Results() {
		responseLookups.WithLabelValues(operation, string(result))
	}
	for _, reason := range []string{"status", "too_large"} {
		responsesNotStored.WithLabelValues(operation, reason)
	}
}

func countGate(group *huma.Group) {
	gate := new(byte)
	group.UseSimpleModifier(func(op *huma.Operation) {
		gates, _ := op.Metadata[gatesMetadataKey].([]*byte)
		if slices.Contains(gates, gate) {
			return
		}
		setMetadata(op, gatesMetadataKey, append(slices.Clip(gates), gate))
	})
}

func setMetadata(op *huma.Operation, key string, value any) {
	meta := make(map[string]any, len(op.Metadata)+1)
	maps.Copy(meta, op.Metadata)
	meta[key] = value
	op.Metadata = meta
}

type gatesPassedKey struct{}

func passGate(ctx huma.Context, next func(huma.Context)) {
	op := ctx.Operation()
	plan, _ := op.Metadata[planMetadataKey].(*responsePlan)
	if plan == nil {
		next(ctx)
		return
	}

	passed, _ := ctx.Context().Value(gatesPassedKey{}).(int)
	passed++
	if gates, _ := op.Metadata[gatesMetadataKey].([]*byte); passed < len(gates) {
		next(huma.WithValue(ctx, gatesPassedKey{}, passed))
		return
	}
	plan.serve(ctx, next)
}

type cachedResponse struct {
	Status  int
	Headers [][2]string
	Body    []byte
}

func (p *responsePlan) serve(ctx huma.Context, next func(huma.Context)) {
	operation := ctx.Operation().OperationID
	auth, ok := CurrentAuth(ctx.Context())
	if !ok {
		cache.RecordBypass(responseKind, cache.BypassAnonymous)
		responseLookups.WithLabelValues(operation, string(cache.Bypass)).Inc()
		next(ctx)
		return
	}
	c := p.cache

	namespaces := p.policy.Namespaces
	if p.policy.PerUser {
		namespaces = append(append([]string{}, namespaces...), cache.User(auth.User.UUID))
	}

	url := ctx.URL()
	request := sha256.Sum256([]byte(url.Path + "?" + url.RawQuery + "\n" + ctx.Header("Accept")))
	key := responseKind + ":" + p.schema() + ":" + operation + ":" +
		auth.User.UUID.String() + ":" + hex.EncodeToString(request[:16])

	found, stamp, result := cache.Lookup[cachedResponse](ctx.Context(), c, key, namespaces)
	responseLookups.WithLabelValues(operation, string(result)).Inc()
	if result == cache.Hit {
		for _, header := range found.Headers {
			ctx.AppendHeader(header[0], header[1])
		}
		ctx.SetHeader(cacheHeader, "HIT")
		ctx.SetStatus(found.Status)
		_, _ = ctx.BodyWriter().Write(found.Body)
		return
	}

	if result == cache.Bypass {
		ctx.SetHeader(cacheHeader, "BYPASS")
	} else {
		ctx.SetHeader(cacheHeader, "MISS")
	}
	recorder := &responseRecorder{humaContext: ctx}
	next(recorder)

	switch {
	case recorder.status != http.StatusOK:
		responsesNotStored.WithLabelValues(operation, "status").Inc()
	case recorder.tooLarge:
		responsesNotStored.WithLabelValues(operation, "too_large").Inc()
	default:
		cache.Set(ctx.Context(), c, key, stamp, cachedResponse{
			Status:  recorder.status,
			Headers: recorder.headers,
			Body:    recorder.body.Bytes(),
		}, responseTTL)
	}
}

type humaContext = huma.Context

type responseRecorder struct {
	humaContext
	status   int
	headers  [][2]string
	body     bytes.Buffer
	tooLarge bool
}

func (r *responseRecorder) SetStatus(code int) {
	r.status = code
	r.humaContext.SetStatus(code)
}

func (r *responseRecorder) SetHeader(name, value string) {
	name = http.CanonicalHeaderKey(name)
	kept := r.headers[:0]
	for _, header := range r.headers {
		if http.CanonicalHeaderKey(header[0]) != name {
			kept = append(kept, header)
		}
	}
	r.headers = append(kept, [2]string{name, value})
	r.humaContext.SetHeader(name, value)
}

func (r *responseRecorder) AppendHeader(name, value string) {
	r.headers = append(r.headers, [2]string{name, value})
	r.humaContext.AppendHeader(name, value)
}

func (r *responseRecorder) BodyWriter() io.Writer {
	return recordingWriter{recorder: r, client: r.humaContext.BodyWriter()}
}

type recordingWriter struct {
	recorder *responseRecorder
	client   io.Writer
}

func (w recordingWriter) Write(p []byte) (int, error) {
	r := w.recorder
	if !r.tooLarge {
		if r.body.Len()+len(p) > maxCachedResponse {
			r.tooLarge = true
			r.body = bytes.Buffer{}
		} else {
			r.body.Write(p)
		}
	}
	return w.client.Write(p)
}

func InvalidateOnWrite(group *huma.Group, c *cache.Cache, namespaces func(ctx huma.Context) []string) {
	if !c.Enabled() {
		return
	}

	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		switch ctx.Method() {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next(ctx)
			return
		}

		tracked, changed := cache.TrackChanges(ctx.Context())
		next(huma.WithContext(ctx, tracked))

		if status := ctx.Status(); status == 0 || status >= http.StatusBadRequest {
			return
		}
		c.Bump(ctx.Context(), append(namespaces(ctx), changed()...)...)
	})
}

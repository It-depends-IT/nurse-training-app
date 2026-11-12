package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
)

type upstream struct {
	Name    string
	SpecURL string
	proxy   *httputil.ReverseProxy
}

func parseUpstreams(raw string) ([]*upstream, error) {
	validName := regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	var upstreams []*upstream

	for entry := range strings.SplitSeq(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		name, specURL, ok := strings.Cut(entry, "=")
		if !ok || !validName.MatchString(name) {
			return nil, fmt.Errorf("invalid upstream %q, expected NAME=SPEC_URL with NAME matching %s", entry, validName)
		}
		u, err := url.Parse(specURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("invalid spec URL for %s: %q", name, specURL)
		}

		target := &url.URL{Scheme: u.Scheme, Host: u.Host}
		upstreams = append(upstreams, &upstream{
			Name:    name,
			SpecURL: specURL,
			proxy: &httputil.ReverseProxy{
				Rewrite: func(r *httputil.ProxyRequest) {
					r.SetURL(target)
					r.SetXForwarded()
				},
			},
		})
	}

	if len(upstreams) == 0 {
		return nil, fmt.Errorf("no upstreams configured")
	}
	return upstreams, nil
}

type Aggregator struct {
	upstreams []*upstream
	ttl       time.Duration
	client    *http.Client
	logger    *slog.Logger

	mu        sync.Mutex
	fetchedAt time.Time
	spec      []byte
	services  map[string][]byte
	routes    map[string]*upstream
	lastGood  map[string]map[string]any
}

func NewAggregator(upstreams []*upstream, ttl time.Duration, logger *slog.Logger) *Aggregator {
	return &Aggregator{
		upstreams: upstreams,
		ttl:       ttl,
		client:    &http.Client{Timeout: 5 * time.Second},
		logger:    logger,
		lastGood:  map[string]map[string]any{},
	}
}

func (a *Aggregator) Spec(ctx context.Context) []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.refreshLocked(ctx)
	return a.spec
}

func (a *Aggregator) Names() []string {
	names := make([]string, len(a.upstreams))
	for i, up := range a.upstreams {
		names[i] = up.Name
	}
	return names
}

func (a *Aggregator) ServiceSpec(ctx context.Context, name string) ([]byte, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.refreshLocked(ctx)
	spec, ok := a.services[name]
	return spec, ok
}

func (a *Aggregator) Route(ctx context.Context, path string) *upstream {
	a.mu.Lock()
	defer a.mu.Unlock()
	if up, ok := a.routes[servicePrefix(path)]; ok {
		return up
	}
	a.refreshLocked(ctx)
	return a.routes[servicePrefix(path)]
}

func (a *Aggregator) refreshLocked(ctx context.Context) {
	if a.spec != nil && time.Since(a.fetchedAt) < a.ttl {
		return
	}

	ctx = context.WithoutCancel(ctx)

	docs := make([]map[string]any, len(a.upstreams))
	errs := make([]error, len(a.upstreams))
	var wg sync.WaitGroup
	for i, up := range a.upstreams {
		wg.Go(func() { docs[i], errs[i] = a.fetch(ctx, up.SpecURL) })
	}
	wg.Wait()

	var sources []source
	var unavailable []string
	services := map[string][]byte{}
	for i, up := range a.upstreams {
		doc := docs[i]
		if errs[i] != nil {
			a.logger.Warn("failed to fetch upstream spec", "upstream", up.Name, "url", up.SpecURL, "error", errs[i])
			doc = a.lastGood[up.Name]
		} else {
			a.lastGood[up.Name] = doc
		}

		if doc == nil {
			unavailable = append(unavailable, up.Name)
			doc = unavailableDoc(up.Name)
		} else {
			sources = append(sources, source{Name: up.Name, Doc: doc})
		}

		spec, err := json.Marshal(serviceDoc(doc))
		if err != nil {
			a.logger.Error("failed to encode upstream spec", "upstream", up.Name, "error", err)
			continue
		}
		services[up.Name] = spec
	}

	description := "Combined API of all Nurse Training App services. Requests made from this page are proxied to the owning service."
	if len(unavailable) > 0 {
		description += "\n\n**Currently unavailable:** " + strings.Join(unavailable, ", ")
	}

	result := merge(map[string]any{
		"title":       "Nurse Training App API",
		"description": description,
		"version":     "0.1.0",
	}, sources)
	for _, w := range result.Warnings {
		a.logger.Warn("merge conflict", "detail", w)
	}

	spec, err := json.Marshal(result.Doc)
	if err != nil {
		a.logger.Error("failed to encode merged spec", "error", err)
		return
	}
	if err := validate(ctx, spec); err != nil {
		a.logger.Warn("merged spec is not valid OpenAPI", "error", err)
	}

	byName := map[string]*upstream{}
	for _, up := range a.upstreams {
		byName[up.Name] = up
	}
	routes := map[string]*upstream{}
	for prefix, name := range result.Prefixes {
		routes[prefix] = byName[name]
	}

	a.spec, a.services, a.routes, a.fetchedAt = spec, services, routes, time.Now()
}

func serviceDoc(doc map[string]any) map[string]any {
	out := copyMap(doc)
	delete(out, "servers")
	return out
}

func unavailableDoc(name string) map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       name,
			"description": "**This service is currently unavailable.** Its API description could not be fetched.",
			"version":     "unknown",
		},
		"paths": map[string]any{},
	}
}

func (a *Aggregator) fetch(ctx context.Context, specURL string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, specURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 10<<20))
	if err != nil {
		return nil, err
	}

	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("decode spec: %w", err)
	}
	if version, _ := doc["openapi"].(string); !strings.HasPrefix(version, "3.0.") {
		return nil, fmt.Errorf("expected an OpenAPI 3.0 document, got openapi %q", version)
	}
	return doc, nil
}

func validate(ctx context.Context, spec []byte) error {
	doc, err := openapi3.NewLoader().LoadFromData(spec)
	if err != nil {
		return err
	}
	return doc.Validate(ctx)
}

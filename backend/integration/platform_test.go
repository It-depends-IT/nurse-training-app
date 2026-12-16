package integration

import (
	"backend/integration/harness"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type openAPI struct {
	OpenAPI    string                                 `json:"openapi"`
	Paths      map[string]map[string]openAPIOperation `json:"paths"`
	Components struct {
		SecuritySchemes map[string]json.RawMessage `json:"securitySchemes"`
	} `json:"components"`
}

type openAPIOperation struct {
	OperationID string                `json:"operationId"`
	Security    []map[string][]string `json:"security"`
	Parameters  []struct {
		Name string `json:"name"`
		In   string `json:"in"`
	} `json:"parameters"`
}

func (op openAPIOperation) hasHeader(name string) bool {
	return slices.ContainsFunc(op.Parameters, func(p struct {
		Name string `json:"name"`
		In   string `json:"in"`
	}) bool {
		return p.In == "header" && p.Name == name
	})
}

func getSpec(t *testing.T, env *harness.Env, url string) openAPI {
	t.Helper()
	res := env.Raw(t, url).Get("").Expect(http.StatusOK)
	var spec openAPI
	res.Decode(&spec)
	return spec
}

// publicOperations are the operations that work without a token. Each of them must be
// protected by Turnstile (docs/code_standards.md).
var publicOperations = []string{
	"Register", "Login", "LoginTwoFactor", "BeginPasskeyLogin", "FinishPasskeyLogin",
	"ForgotPassword", "ResetPassword", "VerifyEmail", "ResendEmailVerification",
}

// passkeyOperations need a token and Turnstile: every auth endpoint does, except
// sessions, roles, /me, /logout and /2fa/* (docs/code_standards.md).
var passkeyOperations = []string{"GetPasskeys", "BeginPasskeyRegistration", "FinishPasskeyRegistration", "DeletePasskey"}

func TestHealthEndpoints(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)

	for name, base := range map[string]string{
		"auth": env.AuthURL, "cms": env.CMSURL, "courses": env.CoursesURL, "docs": env.DocsURL,
	} {
		t.Run(name, func(t *testing.T) {
			env.Raw(t, base).Get("/livez").Expect(http.StatusOK)
			health := env.Raw(t, base).Get("/healthz").Expect(http.StatusOK).Object()
			if health.Str("status") != "ok" {
				t.Fatalf("expected ok, got %v", health)
			}
			if name != "docs" && health.Obj("checks").Str("database") != "ok" {
				t.Fatalf("the readiness check covers the database: %v", health)
			}
			env.Raw(t, base).Get("/nothing-here").Expect(http.StatusNotFound)
		})
	}
}

func TestOpenAPISpecs(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)

	for name, url := range map[string]string{
		"auth": env.AuthURL + "/api/auth", "cms": env.CMSURL + "/api/cms", "courses": env.CoursesURL + "/api/courses",
	} {
		t.Run(name, func(t *testing.T) {
			spec := getSpec(t, env, url+"/openapi.json")
			if !strings.HasPrefix(spec.OpenAPI, "3.1") {
				t.Fatalf("expected OpenAPI 3.1, got %q", spec.OpenAPI)
			}
			if legacy := getSpec(t, env, url+"/openapi-3.0.json"); !strings.HasPrefix(legacy.OpenAPI, "3.0") {
				t.Fatalf("expected OpenAPI 3.0, got %q", legacy.OpenAPI)
			}
			var scheme struct {
				Type string `json:"type"`
				In   string `json:"in"`
				Name string `json:"name"`
			}
			if err := json.Unmarshal(spec.Components.SecuritySchemes["session"], &scheme); err != nil ||
				scheme.Type != "apiKey" || scheme.In != "cookie" || scheme.Name != harness.SessionCookie {
				t.Fatalf("the session cookie security scheme is declared, got %s", spec.Components.SecuritySchemes["session"])
			}
			if _, ok := spec.Components.SecuritySchemes["bearer"]; ok {
				t.Fatal("the bearer security scheme is gone")
			}

			ids := map[string]bool{}
			for path, operations := range spec.Paths {
				for method, op := range operations {
					if op.OperationID == "" || ids[op.OperationID] {
						t.Errorf("%s %s needs a unique operationId, got %q", method, path, op.OperationID)
					}
					ids[op.OperationID] = true
					if !regexp.MustCompile(`^[A-Z][A-Za-z0-9]+$`).MatchString(op.OperationID) {
						t.Errorf("operationId %q is PascalCase", op.OperationID)
					}

					public := slices.Contains(publicOperations, op.OperationID)
					if public == (len(op.Security) > 0) {
						t.Errorf("%s: public=%v but security=%v", op.OperationID, public, op.Security)
					}
					human := public || slices.Contains(passkeyOperations, op.OperationID)
					if human != op.hasHeader("X-Turnstile-Token") {
						t.Errorf("%s: needs Turnstile=%v, but the X-Turnstile-Token header is %v", op.OperationID, human, op.hasHeader("X-Turnstile-Token"))
					}
				}
			}
		})
	}
}

func TestDocsService(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	docs := env.Raw(t, env.DocsURL)

	if res := docs.Get("/").Expect(http.StatusFound); res.Header.Get("Location") != "/api/docs" {
		t.Fatalf("/ redirects to /api/docs, got %q", res.Header.Get("Location"))
	}
	ui := docs.Get("/api/docs").Expect(http.StatusOK)
	if !strings.Contains(ui.Header.Get("Content-Type"), "text/html") || !strings.Contains(string(ui.Body), "/api/docs/openapi.json") {
		t.Fatalf("the Swagger UI lists the merged spec: %s", ui.Body)
	}

	merged := getSpec(t, env, env.DocsURL+"/api/docs/openapi.json")
	total := 0
	for name, url := range map[string]string{
		"Auth": env.AuthURL + "/api/auth", "CMS": env.CMSURL + "/api/cms", "Courses": env.CoursesURL + "/api/courses",
	} {
		own := getSpec(t, env, url+"/openapi.json")
		total += len(own.Paths)
		for path := range own.Paths {
			if _, ok := merged.Paths[path]; !ok {
				t.Errorf("the merged spec misses %s", path)
			}
		}
		single := getSpec(t, env, env.DocsURL+"/api/docs/"+name+"/openapi.json")
		if len(single.Paths) != len(own.Paths) {
			t.Errorf("%s: the docs service serves %d paths, the service %d", name, len(single.Paths), len(own.Paths))
		}
	}
	if len(merged.Paths) != total {
		t.Errorf("the merged spec has %d paths, the services %d", len(merged.Paths), total)
	}
	docs.Get("/api/docs/Nope/openapi.json").Expect(http.StatusNotFound)

	// "Try it out" goes through the docs service to the right service.
	docs.Get("/api/auth/me").ExpectProblem(http.StatusUnauthorized, "not authenticated")
	docs.Token(env.AdminToken(t)).Get("/api/cms/companies").Expect(http.StatusOK)
	docs.Get("/api/elsewhere/thing").Expect(http.StatusNotFound)
}

func TestMetrics(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)

	// Make sure there is traffic to count.
	env.Auth(t, env.AdminToken(t)).Get("/me").Expect(http.StatusOK)
	env.CMS(t, env.AdminToken(t)).Get("/modules").Expect(http.StatusOK)
	env.Courses(t, env.AdminToken(t)).Get("/modules").Expect(http.StatusOK)

	for name, url := range env.MetricsURLs {
		t.Run(name, func(t *testing.T) {
			res, err := env.HTTP.Get(url)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, _ := io.ReadAll(res.Body)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("metrics: %d", res.StatusCode)
			}
			want := []string{`nta_service_info{`, `nta_cache_enabled 1`, `nta_circuit_breaker_state{`}
			if name != "queue-worker" {
				want = append(want, `nta_http_requests_total{`, `nta_http_request_duration_seconds_bucket{`)
			}
			for _, metric := range want {
				if !strings.Contains(string(body), metric) {
					t.Errorf("missing %s", metric)
				}
			}
		})
	}

	// Metrics aren't on the public port.
	env.Raw(t, env.AuthURL).Get("/metrics").Expect(http.StatusNotFound)
	env.Raw(t, env.CMSURL).Get("/api/cms/metrics").Expect(http.StatusNotFound)
}

func TestResponseCache(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	courses := env.Courses(t, training.Trainee.Token)

	if got := courses.Get("/modules").Expect(http.StatusOK).Header.Get("X-Cache"); got != "MISS" {
		t.Fatalf("expected MISS, got %q", got)
	}
	if got := courses.Get("/modules").Expect(http.StatusOK).Header.Get("X-Cache"); got != "HIT" {
		t.Fatalf("expected HIT, got %q", got)
	}

	// Another user has their own entry.
	other := env.NewUser(t, training.Company, harness.InDepartments(training.Company.DepartmentUUID))
	if got := env.Courses(t, other.Token).Get("/modules").Expect(http.StatusOK).Header.Get("X-Cache"); got != "MISS" {
		t.Fatalf("responses are cached per user, got %q", got)
	}

	// A change in the CMS shows at once.
	cms.Put("/modules/"+training.Module, H{"department_uuid": training.Company.DepartmentUUID, "title": "Renamed", "status": "PUBLISHED"}).Expect(http.StatusOK)
	res := courses.Get("/modules").Expect(http.StatusOK)
	if res.Header.Get("X-Cache") == "HIT" || res.Objects()[0].Str("title") != "Renamed" {
		t.Fatalf("a CMS change invalidates the cached courses: %s %s", res.Header.Get("X-Cache"), res.Body)
	}

	// The trainee's own progress shows at once.
	courses.Get(casePath(training)).Expect(http.StatusOK)
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	if got := courses.Get(casePath(training)).Expect(http.StatusOK).Object().Obj("progress").Str("status"); got != "DOING" {
		t.Fatalf("starting a case invalidates the cached case, got %s", got)
	}

	// Errors aren't cached.
	courses.Get("/modules/" + training.Case.UUID).Expect(http.StatusNotFound)
	if got := courses.Get("/modules/" + training.Case.UUID).Expect(http.StatusNotFound).Header.Get("X-Cache"); got == "HIT" {
		t.Fatal("an error response must not be served from the cache")
	}
}

func TestMalformedRequests(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	cms := env.AdminCMS(t)

	cms.Get("/modules/not-a-uuid").ExpectProblem(http.StatusUnprocessableEntity, "validation failed")
	cms.Post("/modules", harness.RawBody{ContentType: "application/json", Data: []byte(`{"title":`)}).Expect(http.StatusBadRequest)
	cms.Post("/modules", harness.RawBody{ContentType: "application/json", Data: []byte(strings.Repeat(`{"a":`, 100000))}).Expect(http.StatusBadRequest)
	// Bodies over the default limit of 1 MiB are refused.
	cms.Post("/modules", harness.RawBody{ContentType: "application/json", Data: []byte(`{"title":"` + strings.Repeat("x", 2<<20) + `"}`)}).
		Expect(http.StatusRequestEntityTooLarge)
	expectNoSuchMethod(t, cms.Do(http.MethodPatch, "/modules/"+env.NewCompany(t).DepartmentUUID, H{}))
}

// expectNoSuchMethod accepts both answers a router gives for a method a path doesn't
// have.
func expectNoSuchMethod(t *testing.T, res *harness.Response) {
	t.Helper()
	if res.StatusCode != http.StatusNotFound && res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 404 or 405, got %s", res)
	}
}

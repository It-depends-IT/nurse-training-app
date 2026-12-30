package integration

import (
	"backend/integration/harness"
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The resilience tests stop and start containers of the stack, so they need to know its
// compose project (run.sh sets it). They don't run in parallel: the other tests would
// fail while a dependency is down. Go runs every non-parallel test before the parallel
// ones resume, so nothing else runs meanwhile.

func compose(t *testing.T, env *harness.Env, args ...string) {
	t.Helper()
	command := []string{"compose", "--env-file", "/dev/null"}
	for _, file := range env.ComposeFiles {
		command = append(command, "-f", file)
	}
	command = append(command, "-p", env.ComposeProject)
	command = append(command, args...)
	out, err := exec.Command("docker", command...).CombinedOutput()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(command, " "), err, out)
	}
}

// outage stops a service and makes sure it is started again, also when the test fails.
func outage(t *testing.T, env *harness.Env, service string) (restore func()) {
	t.Helper()
	if env.ComposeProject == "" || len(env.ComposeFiles) == 0 {
		t.Skip("set NTA_IT_COMPOSE_PROJECT and NTA_IT_COMPOSE_FILES (run.sh does) to run the resilience tests")
	}
	compose(t, env, "stop", service)
	restored := false
	restore = func() {
		if restored {
			return
		}
		restored = true
		compose(t, env, "start", service)
	}
	t.Cleanup(func() {
		restore()
		waitHealthy(t, env)
	})
	return restore
}

func waitHealthy(t *testing.T, env *harness.Env) {
	t.Helper()
	harness.Eventually(t, 2*time.Minute, "every service to be ready again", func() error {
		for _, base := range []string{env.AuthURL, env.CMSURL, env.CoursesURL} {
			res, err := env.HTTP.Get(base + "/healthz")
			if err != nil {
				return err
			}
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				return fmt.Errorf("%s/healthz: %d", base, res.StatusCode)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return env.DB.Ping(ctx)
	})
}

func TestResilienceCacheOutage(t *testing.T) {
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)
	courses.Get("/modules").Expect(http.StatusOK)
	if got := courses.Get("/modules").Expect(http.StatusOK).Header.Get("X-Cache"); got != "HIT" {
		t.Fatalf("expected a cached response, got %q", got)
	}

	restore := outage(t, env, "valkey")

	// Everything keeps working without the cache, and it says so.
	harness.Eventually(t, 30*time.Second, "the cache to be bypassed", func() error {
		if got := courses.Get("/modules").Expect(http.StatusOK).Header.Get("X-Cache"); got != "BYPASS" {
			return fmt.Errorf("X-Cache is %q", got)
		}
		return nil
	})
	env.Auth(t, training.Trainee.Token).Get("/me").Expect(http.StatusOK)
	env.Login(t, training.Trainee.Email, training.Trainee.Password)

	// Changes made while the cache is down can't invalidate it, and logouts can't
	// either...
	env.CMS(t, training.Admin.Token).Put("/modules/"+training.Module, H{"department_uuid": training.Company.DepartmentUUID, "title": "Changed during the outage", "status": "PUBLISHED"}).
		Expect(http.StatusOK)
	loggedOut := env.Login(t, training.Trainee.Email, training.Trainee.Password)
	env.Courses(t, loggedOut).Get("/modules").Expect(http.StatusOK)
	env.Auth(t, loggedOut).Post("/logout", nil).Expect(http.StatusNoContent)
	env.Courses(t, loggedOut).Get("/modules").Expect(http.StatusUnauthorized)

	restore()

	// ...so once it is back, nothing from before the outage may be served.
	harness.Eventually(t, time.Minute, "the cache to be used again", func() error {
		res := courses.Get("/modules").Expect(http.StatusOK)
		if title := res.Objects()[0].Str("title"); title != "Changed during the outage" {
			t.Fatalf("a stale response from before the outage was served: %q (X-Cache %s)", title, res.Header.Get("X-Cache"))
		}
		if res.Header.Get("X-Cache") != "HIT" {
			return fmt.Errorf("X-Cache is %q", res.Header.Get("X-Cache"))
		}
		return nil
	})
	env.Courses(t, loggedOut).Get("/modules").Expect(http.StatusUnauthorized)
}

func TestResilienceBrokerOutage(t *testing.T) {
	env := harness.Get(t)
	training := env.NewTraining(t, true)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())
	courses := env.Courses(t, training.Trainee.Token)

	restore := outage(t, env, "rabbitmq")

	// Requests that publish a message still succeed, quickly.
	started := time.Now()
	forgotPassword(t, env, user.Email, "")
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	submit(t, courses, training, "q2", "true").Expect(http.StatusOK)
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("requests that publish must not hang while the broker is down, took %s", elapsed)
	}
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 1 {
		t.Fatalf("the certificate is issued even though it can't be queued: %v", got)
	}

	restore()

	// The reconciler queues what couldn't be published: resets after a minute,
	// certificates after two.
	env.Mail.WaitFor(t, user.Email, resetSubject, 1, 4*time.Minute)
	env.Mail.WaitFor(t, training.Trainee.Email, certificateSubject, 1, 5*time.Minute)
}

func TestResilienceDatabaseOutage(t *testing.T) {
	env := harness.Get(t)
	restore := outage(t, env, "postgres")

	for name, base := range map[string]string{"auth": env.AuthURL, "cms": env.CMSURL, "courses": env.CoursesURL} {
		harness.Eventually(t, 30*time.Second, name+" to report it isn't ready", func() error {
			live := env.Raw(t, base).Get("/livez")
			if live.StatusCode != http.StatusOK {
				t.Fatalf("%s: /livez stays 200 while the database is down, got %d", name, live.StatusCode)
			}
			if ready := env.Raw(t, base).Get("/healthz"); ready.StatusCode != http.StatusServiceUnavailable {
				return fmt.Errorf("/healthz is %d", ready.StatusCode)
			}
			return nil
		})
	}

	// Requests fail fast with a 5xx, without details.
	started := time.Now()
	res := env.Auth(t, "").Post("/login", H{"email": harness.SeedAdminEmail, "password": harness.SeedPassword})
	if res.StatusCode < 500 || strings.Contains(strings.ToLower(string(res.Body)), "postgres") || strings.Contains(string(res.Body), "dial") {
		t.Fatalf("expected a 5xx without details, got %s", res)
	}
	if elapsed := time.Since(started); elapsed > 35*time.Second {
		t.Fatalf("a request must not hang while the database is down, took %s", elapsed)
	}

	restore()
	waitHealthy(t, env)
	env.Login(t, harness.SeedAdminEmail, harness.SeedPassword)
}

func TestDatabaseManagerIsIdempotent(t *testing.T) {
	env := harness.Get(t)
	if env.ComposeProject == "" || len(env.ComposeFiles) == 0 {
		t.Skip("set NTA_IT_COMPOSE_PROJECT and NTA_IT_COMPOSE_FILES (run.sh does) to run db-manager again")
	}
	before := env.Count(t, "SELECT count(*) FROM users")

	// Migrating and seeding a database that is already up to date changes nothing.
	compose(t, env, "run", "--rm", "--no-deps", "db-manager")

	if after := env.Count(t, "SELECT count(*) FROM users"); after != before {
		t.Fatalf("running db-manager again changed the number of users from %d to %d", before, after)
	}
	if n := env.Count(t, "SELECT count(*) FROM companies WHERE domain = 'demo-hospital.test'"); n != 1 {
		t.Fatalf("the seed company exists once, found %d", n)
	}
	env.Login(t, harness.SeedAdminEmail, harness.SeedPassword)
}

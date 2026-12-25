package integration

import (
	"backend/integration/harness"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// auditLogs lists the entries that match the filters, newest first.
func auditLogs(t *testing.T, api harness.API, filters H) []H {
	t.Helper()
	query := url.Values{}
	for name, value := range filters {
		query.Set(name, fmt.Sprint(value))
	}
	return api.Get("/audit-logs?" + query.Encode()).Expect(http.StatusOK).Objects()
}

// auditLog expects exactly one entry that matches the filters.
func auditLog(t *testing.T, api harness.API, filters H) H {
	t.Helper()
	logs := auditLogs(t, api, filters)
	if len(logs) != 1 {
		t.Fatalf("expected one entry for %v, got %d: %v", filters, len(logs), logs)
	}
	return logs[0]
}

func expectChange(t *testing.T, log H, column string, before, after any) {
	t.Helper()
	change := log.Obj("changes").Obj(column)
	if change == nil || change["old"] != before || change["new"] != after {
		t.Fatalf("expected %s to change from %v to %v, got %v", column, before, after, log.Obj("changes"))
	}
}

func TestAuditLogsRecordWhoChangedWhat(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	user := harness.Create(t, cms, "/users", H{"email": company.Email("audited"), "name_first": "Before", "status": "ACTIVE", "company_uuid": company.UUID})
	id := user.Str("uuid")
	body := H{"email": user.Str("email"), "name_first": "After", "status": "ACTIVE", "company_uuid": company.UUID}
	cms.Put("/users/"+id, body).Expect(http.StatusOK)
	// Saving without a change is not a change.
	cms.Put("/users/"+id, body).Expect(http.StatusOK)
	cms.Delete("/users/" + id).Expect(http.StatusNoContent)

	logs := auditLogs(t, cms, H{"resource": "users", "resource_id": id})
	if len(logs) != 3 || logs[0].Str("action") != "DELETE" || logs[1].Str("action") != "UPDATE" || logs[2].Str("action") != "CREATE" {
		t.Fatalf("expected a DELETE, an UPDATE and a CREATE, got %v", logs)
	}
	for i, operation := range []string{"DeleteUser", "UpdateUser", "PostUser"} {
		log := logs[i]
		if log.Str("actor_uuid") != admin.UUID || log.Str("actor_email") != admin.Email || log.Str("company_uuid") != company.UUID ||
			log.Str("service") != "cms" || log.Str("operation") != operation || log.Str("user_agent") != harness.UserAgent ||
			log.Str("ip_address") == "" || log.Str("request_uuid") == "" || log.Str("created_at") == "" {
			t.Fatalf("the entry says who did what, from where: %v", log)
		}
	}
	expectChange(t, logs[2], "name_first", nil, "Before")
	expectChange(t, logs[1], "name_first", "Before", "After")
	if len(logs[1].Obj("changes")) != 1 {
		t.Fatalf("an update only holds what changed: %v", logs[1])
	}
	expectChange(t, logs[0], "name_first", "After", nil)

	single := cms.Get("/audit-logs/" + logs[0].Str("uuid")).Expect(http.StatusOK).Object()
	if single.Str("resource_id") != id {
		t.Fatalf("unexpected entry %v", single)
	}
	cms.Get("/audit-logs/"+uuid.NewString()).ExpectProblem(http.StatusNotFound, "audit log not found")
}

// Every kind of content must be traceable to its company, however deep it is nested, and
// a cascade must leave an entry for each row it deletes.
func TestAuditLogsCoverContentAndCascades(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	question := training.Case.Questions["q1"]
	option := training.Case.Option("q1", "right")

	for resource, id := range map[string]string{
		"modules": training.Module, "cases": training.Case.UUID, "questions": question, "options": option,
	} {
		log := auditLog(t, cms, H{"resource": resource, "resource_id": id, "action": "CREATE"})
		if log.Str("company_uuid") != training.Company.UUID || log.Str("actor_uuid") != training.Admin.UUID {
			t.Fatalf("unexpected %s entry %v", resource, log)
		}
	}

	cms.Delete("/modules/" + training.Module).Expect(http.StatusNoContent)
	deleted := auditLog(t, cms, H{"resource": "modules", "resource_id": training.Module, "action": "DELETE"})
	for resource, id := range map[string]string{"cases": training.Case.UUID, "questions": question, "options": option} {
		log := auditLog(t, cms, H{"resource": resource, "resource_id": id, "action": "DELETE", "request_uuid": deleted.Str("request_uuid")})
		if log.Str("company_uuid") != training.Company.UUID || log.Str("operation") != "DeleteModule" {
			t.Fatalf("unexpected %s entry %v", resource, log)
		}
	}
	if logs := auditLogs(t, cms, H{"resource": "cases", "resource_id": training.Case.UUID, "action": "UPDATE", "request_uuid": deleted.Str("request_uuid")}); len(logs) != 0 {
		t.Fatalf("archiving is part of deleting, not an entry of its own: %v", logs)
	}
}

func TestAuditLogsRecordCourseProgress(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	key := training.Trainee.UUID + "/" + training.Case.UUID

	env.Courses(t, training.Trainee.Token).Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	started := auditLog(t, cms, H{"resource": "user_case_progress", "resource_id": key})
	if started.Str("actor_uuid") != training.Trainee.UUID || started.Str("service") != "courses" || started.Str("operation") != "StartCase" {
		t.Fatalf("unexpected entry %v", started)
	}

	// An admin who changes someone's result is the actor, not the trainee.
	cms.Put("/user-case-progress/"+key, H{"status": "COMPLETED"}).Expect(http.StatusOK)
	changed := auditLog(t, cms, H{"resource": "user_case_progress", "resource_id": key, "action": "UPDATE"})
	if changed.Str("actor_uuid") != training.Admin.UUID {
		t.Fatalf("unexpected entry %v", changed)
	}
	expectChange(t, changed, "status", "DOING", "COMPLETED")
}

func TestAuditLogsRecordLogins(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)
	user := env.NewUser(t, company, harness.WithoutLogin())
	public := env.Auth(t, "")

	public.Post("/login", H{"email": user.Email, "password": "wrong-password"}).Expect(http.StatusUnauthorized)
	failed := auditLog(t, cms, H{"action": "LOGIN_FAILED", "resource": "users", "resource_id": user.UUID})
	if !failed.IsNull("actor_uuid") || failed.Obj("changes").Str("reason") != "invalid email or password" || failed.Str("ip_address") == "" {
		t.Fatalf("a failed login has a target but no actor: %v", failed)
	}
	if strings.Contains(fmt.Sprint(failed), "wrong-password") {
		t.Fatalf("passwords must never be logged: %v", failed)
	}

	unknown := company.Email("nobody")
	public.Post("/login", H{"email": unknown, "password": "wrong-password"}).Expect(http.StatusUnauthorized)
	if n := env.Count(t, "SELECT count(*) FROM audit_logs WHERE action = 'LOGIN_FAILED' AND resource_id IS NULL AND changes ->> 'email' = $1", unknown); n != 1 {
		t.Fatalf("expected one entry for the unknown address, got %d", n)
	}

	token := env.Login(t, user.Email, user.Password)
	login := auditLog(t, cms, H{"action": "LOGIN", "actor_uuid": user.UUID})
	if login.Str("resource") != "tokens" || login.Str("actor_email") != user.Email || login.Str("company_uuid") != company.UUID {
		t.Fatalf("unexpected entry %v", login)
	}
	env.Auth(t, token).Post("/logout", nil).Expect(http.StatusNoContent)
	logout := auditLog(t, cms, H{"action": "SESSION_REVOKED", "actor_uuid": user.UUID})
	if logout.Str("resource_id") != login.Str("resource_id") || logout.Str("operation") != "Logout" {
		t.Fatalf("logging out ends the session of the login: %v", logout)
	}

	// An admin who deactivates a user also ends their sessions.
	env.Login(t, user.Email, user.Password)
	cms.Put("/users/"+user.UUID, H{"email": user.Email, "status": "INACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK)
	auditLog(t, cms, H{"action": "SESSION_REVOKED", "actor_uuid": admin.UUID})
}

func TestAuditLogsNeverHoldSecrets(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company)
	secret := enableTwoFactor(t, env, user.Token)

	var hash, changes string
	env.QueryRow(t, "SELECT password_hash FROM users WHERE uuid = $1", []any{user.UUID}, &hash)
	env.QueryRow(t, "SELECT string_agg(changes::text, ' ') FROM audit_logs WHERE resource = 'users' AND resource_id = $1", []any{user.UUID}, &changes)
	if !strings.Contains(changes, "password_hash") || !strings.Contains(changes, "totp_secret") || !strings.Contains(changes, "[REDACTED]") {
		t.Fatalf("a changed secret is logged without its value: %s", changes)
	}
	if strings.Contains(changes, secret) || strings.Contains(changes, hash) {
		t.Fatal("a secret ended up in the audit logs")
	}
}

func TestAuditLogsRecordPermissionChanges(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms, auth := env.CMS(t, admin.Token), env.Auth(t, admin.Token)

	role := env.NewRole(t, auth, company.UUID, map[string]string{"CASES": "READ", "TERMS": "READ", "USERS": "READ"})
	updated := auth.Put("/companies/"+company.UUID+"/roles/"+role, H{
		"name": harness.Unique("role"), "is_default": false,
		"permissions": harness.PermissionList(map[string]string{"CASES": "WRITE", "TERMS": "READ", "THEORIES": "READ"}),
	}).Expect(http.StatusOK).Object()
	if len(updated.List("permissions")) != 3 {
		t.Fatalf("the update replaces the permissions: %v", updated)
	}

	log := auditLog(t, cms, H{"resource": "roles", "resource_id": role, "action": "UPDATE"})
	request := log.Str("request_uuid")
	expectChange(t, auditLog(t, cms, H{"request_uuid": request, "resource_id": role + "/CASES"}), "access", "READ", "WRITE")
	expectChange(t, auditLog(t, cms, H{"request_uuid": request, "resource_id": role + "/THEORIES"}), "access", nil, "READ")
	expectChange(t, auditLog(t, cms, H{"request_uuid": request, "resource_id": role + "/USERS"}), "access", "READ", nil)
	if logs := auditLogs(t, cms, H{"request_uuid": request}); len(logs) != 4 {
		t.Fatalf("an unchanged permission has no entry: %v", logs)
	}

	user := env.NewUser(t, company, harness.WithoutLogin())
	auth.Post("/companies/"+company.UUID+"/users/"+user.UUID+"/roles", H{"role_uuid": role}).Expect(http.StatusCreated)
	granted := auditLog(t, cms, H{"resource": "user_roles", "resource_id": user.UUID + "/" + role})
	if granted.Str("action") != "CREATE" || granted.Str("actor_uuid") != admin.UUID || granted.Str("service") != "auth" {
		t.Fatalf("unexpected entry %v", granted)
	}
}

func TestAuditLogsRecordDeniedRequests(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	user := env.NewUser(t, company)
	cms := env.CMS(t, admin.Token)

	target := "/users/" + admin.UUID
	env.CMS(t, user.Token).Delete(target).Expect(http.StatusForbidden)
	env.Auth(t, user.Token).Post("/companies/"+company.UUID+"/roles", H{"name": "x", "is_default": false, "permissions": []H{}}).Expect(http.StatusForbidden)

	// The entry is written right after the response.
	harness.Eventually(t, 5*time.Second, "both denials to be recorded", func() error {
		logs := auditLogs(t, cms, H{"action": "ACCESS_DENIED", "actor_uuid": user.UUID})
		if len(logs) != 2 {
			return fmt.Errorf("expected 2 entries, got %v", logs)
		}
		if logs[0].Str("operation") != "PostRole" || logs[1].Str("operation") != "DeleteUser" || logs[1].Obj("changes").Str("path") != "/api/cms"+target {
			t.Fatalf("unexpected entries %v", logs)
		}
		return nil
	})
}

func TestAuditLogsAccess(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company, other := env.NewCompany(t), env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	reader := env.NewUser(t, company, harness.WithPermissions(map[string]string{"AUDIT_LOGS": "READ"}))
	unrelated := env.NewUser(t, company, harness.WithPermissions(map[string]string{"USERS": "WRITE"}))

	env.CMS(t, "").Get("/audit-logs").Expect(http.StatusUnauthorized)
	env.CMS(t, unrelated.Token).Get("/audit-logs").ExpectProblem(http.StatusForbidden, "insufficient permissions")

	foreign := auditLog(t, env.AdminCMS(t), H{"resource": "companies", "resource_id": other.UUID})
	for _, user := range []*harness.User{admin, reader} {
		cms := env.CMS(t, user.Token)
		for _, log := range auditLogs(t, cms, H{"limit": 500}) {
			if log.Str("company_uuid") != company.UUID {
				t.Fatalf("an entry of another company is visible: %v", log)
			}
		}
		if logs := auditLogs(t, cms, H{"company_uuid": other.UUID}); len(logs) != 0 {
			t.Fatalf("filtering on another company must not show its entries: %v", logs)
		}
		cms.Get("/audit-logs/" + foreign.Str("uuid")).Expect(http.StatusNotFound)
	}

	// There is nothing to change or delete them with, also not for a general admin.
	api := env.AdminCMS(t)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		expectNoSuchMethod(t, api.Do(method, "/audit-logs", H{}))
		expectNoSuchMethod(t, api.Do(method, "/audit-logs/"+foreign.Str("uuid"), H{}))
	}
}

func TestAuditLogsPagination(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	filters := H{"company_uuid": training.Company.UUID, "action": "CREATE", "actor_uuid": training.Admin.UUID}

	all := harness.UUIDs(auditLogs(t, cms, filters))
	paged := []string{}
	filters["limit"] = 4
	for {
		page := harness.UUIDs(auditLogs(t, cms, filters))
		paged = append(paged, page...)
		if len(page) < 4 {
			break
		}
		filters["before"] = page[len(page)-1]
	}
	if len(all) < 5 || strings.Join(all, ",") != strings.Join(paged, ",") {
		t.Fatalf("the pages hold every entry once, in order:\n%v\n%v", all, paged)
	}

	cms.Get("/audit-logs?limit=501").Expect(http.StatusUnprocessableEntity)
	tomorrow := url.QueryEscape(time.Now().Add(24 * time.Hour).Format(time.RFC3339))
	if logs := cms.Get("/audit-logs?from=" + tomorrow).Expect(http.StatusOK).Objects(); len(logs) != 0 {
		t.Fatalf("nothing happened after tomorrow: %v", logs)
	}
}

// The tests connect as the owner of the table and as a superuser, so what is rejected
// here is rejected for every service.
func TestAuditLogsCannotBeChangedOrDeleted(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	insert := func(age string) string {
		var id string
		env.QueryRow(t, "INSERT INTO audit_logs (action, company_uuid, created_at) VALUES ('UPDATE', $1, now() - $2::text::interval) RETURNING uuid::text",
			[]any{company.UUID, age}, &id)
		return id
	}
	// Older than every retention would allow, but not deleted by a prune. The stack prunes
	// at startup and then every hour, so queue-worker doesn't interfere.
	old, young := insert("5 years"), insert("27 days")

	attempt := func(settings []string, sql string, args ...any) error {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return pgx.BeginFunc(ctx, env.DB, func(tx pgx.Tx) error {
			for _, setting := range settings {
				if _, err := tx.Exec(ctx, setting); err != nil {
					t.Fatalf("%s: %v", setting, err)
				}
			}
			_, err := tx.Exec(ctx, sql, args...)
			return err
		})
	}
	prune := []string{"SET LOCAL audit.prune = 'on'"}
	replica := []string{"SET LOCAL session_replication_role = 'replica'"}

	for name, err := range map[string]error{
		"update":                    attempt(nil, "UPDATE audit_logs SET actor_email = 'someone@else' WHERE uuid = $1", old),
		"update while pruning":      attempt(prune, "UPDATE audit_logs SET created_at = now() - interval '1 year' WHERE uuid = $1", young),
		"delete an old one":         attempt(nil, "DELETE FROM audit_logs WHERE uuid = $1", old),
		"delete without triggers":   attempt(replica, "DELETE FROM audit_logs WHERE uuid = $1", old),
		"delete a young one":        attempt(nil, "DELETE FROM audit_logs WHERE uuid = $1", young),
		"prune a young one":         attempt(prune, "DELETE FROM audit_logs WHERE uuid = $1", young),
		"prune an old and a young":  attempt(prune, "DELETE FROM audit_logs WHERE uuid::text IN ($1, $2)", old, young),
		"truncate":                  attempt(nil, "TRUNCATE audit_logs"),
		"truncate while pruning":    attempt(prune, "TRUNCATE audit_logs"),
		"truncate without triggers": attempt(replica, "TRUNCATE audit_logs"),
	} {
		if err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: expected the database to reject it, got %v", name, err)
		}
	}

	// Deleting what the entries are about leaves them alone.
	env.AdminCMS(t).Delete("/companies/" + company.UUID).Expect(http.StatusNoContent)
	if n := env.Count(t, "SELECT count(*) FROM audit_logs WHERE uuid::text IN ($1, $2)", old, young); n != 2 {
		t.Fatalf("expected both entries to be still there, found %d", n)
	}
	auditLog(t, env.AdminCMS(t), H{"resource": "companies", "resource_id": company.UUID, "action": "DELETE"})
}

// A change that can't be logged must not happen.
func TestChangesAreRolledBackWithTheirAuditLog(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := env.DB.Exec(ctx, "UPDATE companies SET name = 'x' WHERE uuid = $1", company.UUID)
	if err != nil {
		t.Fatal(err)
	}
	var service, actor *string
	env.QueryRow(t, "SELECT service, actor_uuid::text FROM audit_logs WHERE resource = 'companies' AND resource_id = $1 AND action = 'UPDATE'",
		[]any{company.UUID}, &service, &actor)
	if service != nil || actor != nil {
		t.Fatalf("a change made directly in the database is logged without a service or actor, got %v %v", service, actor)
	}

	err = pgx.BeginFunc(ctx, env.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL audit.context = '{\"actor_uuid\": \"broken\"}'"); err != nil {
			t.Fatal(err)
		}
		_, err := tx.Exec(ctx, "UPDATE companies SET name = 'y' WHERE uuid = $1", company.UUID)
		return err
	})
	if err == nil {
		t.Fatal("the update must fail with its audit log")
	}
	if n := env.Count(t, "SELECT count(*) FROM companies WHERE uuid = $1 AND name = 'x'", company.UUID); n != 1 {
		t.Fatal("the update must be rolled back")
	}
}

func TestQueueWorkerPrunesAuditLogs(t *testing.T) {
	env := harness.Get(t)
	if env.ComposeProject == "" || len(env.ComposeFiles) == 0 {
		t.Skip("set NTA_IT_COMPOSE_PROJECT and NTA_IT_COMPOSE_FILES (run.sh does) to restart queue-worker")
	}

	// The stack runs with AUDIT_LOG_RETENTION_MONTHS=1. A batch is 5000 entries.
	marker := uuid.NewString()
	env.Exec(t, `INSERT INTO audit_logs (action, resource, resource_id, created_at)
		SELECT 'UPDATE', 'prune-test', $1, now() - interval '1 month 1 day' FROM generate_series(1, 5100)`, marker)
	env.Exec(t, `INSERT INTO audit_logs (action, resource, resource_id, created_at)
		SELECT 'UPDATE', 'prune-test', $1, now() - interval '1 month' + interval '1 day' FROM generate_series(1, 3)`, marker)
	last := env.Count(t, "SELECT count(*) FROM audit_logs WHERE action = 'PRUNE'")

	compose(t, env, "restart", "queue-worker")

	harness.Eventually(t, 30*time.Second, "the expired entries to be pruned", func() error {
		if n := env.Count(t, "SELECT count(*) FROM audit_logs WHERE resource_id = $1", marker); n != 3 {
			return fmt.Errorf("%d entries left", n)
		}
		return nil
	})
	if n := env.Count(t, "SELECT count(*) FROM audit_logs WHERE action = 'PRUNE' AND service = 'queue-worker' AND (changes ->> 'retention_months')::int = 1"); n != last+2 {
		t.Fatalf("each of the two batches is recorded, got %d entries", n-last)
	}
}

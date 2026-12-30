package integration

import (
	"backend/integration/harness"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestCompanyCRUD(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	cms := env.AdminCMS(t)

	name := harness.Unique("acme")
	company := harness.Create(t, cms, "/companies", H{"name": name, "description": "A company", "domain": name + ".it.test"})
	id := company.Str("uuid")
	if company.Str("name") != name || company.Str("domain") != name+".it.test" || company.Has("deleted_at") {
		t.Fatalf("unexpected company: %v", company)
	}

	if got := cms.Get("/companies/" + id).Expect(http.StatusOK).Object(); got.Str("uuid") != id {
		t.Fatalf("unexpected company: %v", got)
	}
	if harness.Find(cms.Get("/companies").Expect(http.StatusOK).Objects(), "uuid", id) == nil {
		t.Fatal("the new company is listed")
	}

	// Domains are unique, ignoring case.
	cms.Post("/companies", H{"name": "Copy", "domain": strings.ToUpper(name) + ".IT.TEST"}).
		ExpectProblem(http.StatusConflict, "a company with this domain already exists")
	other := harness.Create(t, cms, "/companies", H{"name": "Other", "domain": harness.Unique("other") + ".it.test"})
	cms.Put("/companies/"+other.Str("uuid"), H{"name": "Other", "domain": name + ".it.test"}).Expect(http.StatusConflict)
	// Keeping the own domain is fine, and companies without a domain don't collide.
	cms.Put("/companies/"+id, H{"name": name + " renamed", "domain": name + ".it.test"}).Expect(http.StatusOK)
	harness.Create(t, cms, "/companies", H{"name": "No domain 1"})
	harness.Create(t, cms, "/companies", H{"name": "No domain 2"})

	cms.Post("/companies", H{"name": strings.Repeat("x", 256)}).Expect(http.StatusUnprocessableEntity)
	cms.Get("/companies/"+uuid.NewString()).ExpectProblem(http.StatusNotFound, "company not found")
	cms.Put("/companies/"+uuid.NewString(), H{"name": "x"}).Expect(http.StatusNotFound)
	cms.Get("/companies/not-a-uuid").Expect(http.StatusUnprocessableEntity)

	cms.Delete("/companies/" + id).Expect(http.StatusNoContent)
	cms.Get("/companies/" + id).Expect(http.StatusNotFound)
	cms.Delete("/companies/" + id).Expect(http.StatusNotFound)

	// The domain of a deleted company can be used again.
	harness.Create(t, cms, "/companies", H{"name": "Reuse", "domain": name + ".it.test"})
}

func TestDeletingACompanyRemovesEverythingInIt(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	trainee := training.Trainee

	env.Courses(t, trainee.Token).Post("/modules/"+training.Module+"/cases/"+training.Case.UUID+"/start", nil).Expect(http.StatusOK)

	env.AdminCMS(t).Delete("/companies/" + training.Company.UUID).Expect(http.StatusNoContent)

	// The users are gone, and with them their sessions.
	env.Courses(t, trainee.Token).Get("/modules").Expect(http.StatusUnauthorized)
	env.Auth(t, training.Admin.Token).Get("/me").Expect(http.StatusUnauthorized)
	env.Auth(t, "").Post("/login", H{"email": trainee.Email, "password": trainee.Password}).Expect(http.StatusUnauthorized)

	// Everything is soft deleted, and content is archived.
	cms := env.AdminCMS(t)
	cms.Get("/company-departments/" + training.Company.DepartmentUUID).Expect(http.StatusNotFound)
	cms.Get("/modules/" + training.Module).Expect(http.StatusNotFound)
	cms.Get("/cases/" + training.Case.UUID).Expect(http.StatusNotFound)
	cms.Get("/questions/" + training.Case.Questions["q1"]).Expect(http.StatusNotFound)
	cms.Get("/users/" + trainee.UUID).Expect(http.StatusNotFound)

	var status string
	env.QueryRow(t, "SELECT status FROM cases WHERE uuid = $1 AND deleted_at IS NOT NULL", []any{training.Case.UUID}, &status)
	if status != "ARCHIVED" {
		t.Fatalf("a case deleted with its company is archived, got %q", status)
	}
	for table, query := range map[string]string{
		"users":               "SELECT count(*) FROM users WHERE company_uuid = $1 AND deleted_at IS NULL",
		"company_departments": "SELECT count(*) FROM company_departments WHERE company_uuid = $1 AND deleted_at IS NULL",
		"modules":             "SELECT count(*) FROM modules m JOIN company_departments d ON d.uuid = m.department_uuid WHERE d.company_uuid = $1 AND m.deleted_at IS NULL",
		"options": `SELECT count(*) FROM options o JOIN questions q ON q.uuid = o.question_uuid JOIN cases c ON c.uuid = q.case_uuid
			JOIN modules m ON m.uuid = c.module_uuid JOIN company_departments d ON d.uuid = m.department_uuid WHERE d.company_uuid = $1 AND o.deleted_at IS NULL`,
		"terms": `SELECT count(*) FROM terms tm JOIN cases c ON c.uuid = tm.case_uuid
			JOIN modules m ON m.uuid = c.module_uuid JOIN company_departments d ON d.uuid = m.department_uuid WHERE d.company_uuid = $1 AND tm.deleted_at IS NULL`,
		"user_case_progress": `SELECT count(*) FROM user_case_progress p JOIN users u ON u.uuid = p.user_uuid WHERE u.company_uuid = $1 AND p.deleted_at IS NULL`,
		"tokens":             `SELECT count(*) FROM tokens tk JOIN users u ON u.uuid = tk.user_uuid WHERE u.company_uuid = $1 AND tk.revoked_at IS NULL`,
	} {
		if n := env.Count(t, query, training.Company.UUID); n != 0 {
			t.Errorf("%d %s of the deleted company are left", n, table)
		}
	}
}

func TestDepartmentCRUD(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	department := harness.Create(t, cms, "/company-departments", H{"name": "ICU", "description": "Intensive care", "company_uuid": company.UUID})
	id := department.Str("uuid")
	if department.Str("company_uuid") != company.UUID || department.Obj("company").Str("uuid") != company.UUID {
		t.Fatalf("a department embeds its company: %v", department)
	}

	// Departments of other companies are out of reach.
	cms.Post("/company-departments", H{"name": "Theirs", "company_uuid": other.UUID}).ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")
	cms.Post("/company-departments", H{"name": "Nowhere", "company_uuid": uuid.NewString()}).Expect(http.StatusUnprocessableEntity)
	cms.Get("/company-departments/"+other.DepartmentUUID).ExpectProblem(http.StatusNotFound, "company department not found")
	cms.Put("/company-departments/"+other.DepartmentUUID, H{"name": "Mine", "company_uuid": company.UUID}).Expect(http.StatusNotFound)
	cms.Delete("/company-departments/" + other.DepartmentUUID).Expect(http.StatusNotFound)
	cms.Put("/company-departments/"+id, H{"name": "Moved", "company_uuid": other.UUID}).Expect(http.StatusUnprocessableEntity)

	updated := cms.Put("/company-departments/"+id, H{"name": "Intensive Care Unit", "company_uuid": company.UUID}).Expect(http.StatusOK).Object()
	if updated.Str("name") != "Intensive Care Unit" || !updated.IsNull("description") {
		t.Fatalf("PUT replaces the department: %v", updated)
	}

	// Filter by company.
	if got := env.AdminCMS(t).Get("/company-departments?company_uuid=" + company.UUID).Expect(http.StatusOK).Objects(); len(got) != 2 {
		t.Fatalf("expected the two departments of the company, got %v", got)
	}

	// Deleting a department archives its modules and removes memberships.
	module := harness.Create(t, cms, "/modules", H{"department_uuid": id, "title": "ICU basics", "status": "PUBLISHED"})
	member := env.NewUser(t, company, harness.InDepartments(id))
	cms.Delete("/company-departments/" + id).Expect(http.StatusNoContent)
	cms.Get("/company-departments/" + id).Expect(http.StatusNotFound)
	cms.Get("/modules/" + module.Str("uuid")).Expect(http.StatusNotFound)
	if got := cms.Get("/user-departments?user_uuid=" + member.UUID).Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("memberships of a deleted department are removed, got %v", got)
	}
	cms.Post("/modules", H{"department_uuid": id, "title": "Too late"}).Expect(http.StatusUnprocessableEntity)
}

func TestUserCRUD(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	manager := env.NewUser(t, company, harness.WithPermissions(map[string]string{"USERS": "WRITE"}))
	cms := env.CMS(t, manager.Token)

	email := company.Email("new")
	user := harness.Create(t, cms, "/users", H{"name_first": "Nina", "name_last": "Nurse", "email": email, "status": "ONBOARDING", "company_uuid": company.UUID})
	id := user.Str("uuid")
	if user.Str("email") != email || user.Str("status") != "ONBOARDING" || user.IsNull("email_verified_at") || user.Bool("totp_enabled") {
		t.Fatalf("a user created in the CMS has a verified email address: %v", user)
	}
	for _, secret := range []string{"password_hash", "totp_secret", "password_changed_at"} {
		if user.Has(secret) {
			t.Fatalf("the user response leaks %s: %v", secret, user)
		}
	}
	if user.Obj("company").Str("uuid") != company.UUID {
		t.Fatalf("a user embeds the company: %v", user)
	}

	// Email addresses are unique, ignoring case, over all companies.
	cms.Post("/users", H{"email": strings.ToUpper(email), "status": "ACTIVE", "company_uuid": company.UUID}).
		ExpectProblem(http.StatusConflict, "a user with this email address already exists")
	env.AdminCMS(t).Post("/users", H{"email": email, "status": "ACTIVE", "company_uuid": other.UUID}).Expect(http.StatusConflict)
	cms.Post("/users", H{"email": harness.SeedAdminEmail, "status": "ACTIVE", "company_uuid": company.UUID}).Expect(http.StatusConflict)

	for label, body := range map[string]H{
		"invalid email":    {"email": "not-an-email", "status": "ACTIVE", "company_uuid": company.UUID},
		"unknown status":   {"email": company.Email("x"), "status": "SLEEPING", "company_uuid": company.UUID},
		"missing company":  {"email": company.Email("x"), "status": "ACTIVE"},
		"long first name":  {"email": company.Email("x"), "status": "ACTIVE", "company_uuid": company.UUID, "name_first": strings.Repeat("x", 256)},
		"password in body": {"email": company.Email("x"), "status": "ACTIVE", "company_uuid": company.UUID, "password": "sneaky-password"},
	} {
		t.Run(label, func(t *testing.T) {
			cms.Post("/users", body).Expect(http.StatusUnprocessableEntity)
		})
	}
	cms.Post("/users", H{"email": other.Email("x"), "status": "ACTIVE", "company_uuid": other.UUID}).
		ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")

	// An update keeps the password, 2FA and verification.
	env.SetPassword(t, id)
	token := env.Login(t, email, harness.DefaultPassword)
	updated := cms.Put("/users/"+id, H{"name_first": "Nina", "email": email, "status": "ACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK).Object()
	if updated.Str("status") != "ACTIVE" || !updated.IsNull("name_last") || updated.IsNull("email_verified_at") {
		t.Fatalf("unexpected updated user: %v", updated)
	}
	env.Login(t, email, harness.DefaultPassword)
	env.Auth(t, token).Get("/me").Expect(http.StatusOK)

	cms.Put("/users/"+id, H{"email": email, "status": "ACTIVE", "company_uuid": other.UUID}).ExpectProblem(http.StatusUnprocessableEntity, "users can't move to another company")
	cms.Put("/users/"+id, H{"email": harness.SeedNurseEmail, "status": "ACTIVE", "company_uuid": company.UUID}).Expect(http.StatusConflict)

	// Users of another company don't exist for this manager.
	stranger := env.NewUser(t, other)
	cms.Get("/users/"+stranger.UUID).ExpectProblem(http.StatusNotFound, "user not found")
	cms.Put("/users/"+stranger.UUID, H{"email": stranger.Email, "status": "INACTIVE", "company_uuid": other.UUID}).Expect(http.StatusNotFound)
	cms.Delete("/users/" + stranger.UUID).Expect(http.StatusNotFound)
	env.Courses(t, stranger.Token).Get("/modules").Expect(http.StatusOK)

	// Deleting a user ends their sessions, and frees the address.
	cms.Delete("/users/" + id).Expect(http.StatusNoContent)
	cms.Get("/users/" + id).Expect(http.StatusNotFound)
	env.Auth(t, token).Get("/me").Expect(http.StatusUnauthorized)
	env.Auth(t, "").Post("/login", H{"email": email, "password": harness.DefaultPassword}).Expect(http.StatusUnauthorized)
	harness.Create(t, cms, "/users", H{"email": email, "status": "ACTIVE", "company_uuid": company.UUID})
}

func TestDeactivatingAUserEndsTheirSessionsAtOnce(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithPermissions(map[string]string{"MODULES": "READ"}), harness.InDepartments(company.DepartmentUUID))

	// Warm every cache.
	for range 2 {
		env.Auth(t, user.Token).Get("/me").Expect(http.StatusOK)
		env.CMS(t, user.Token).Get("/modules").Expect(http.StatusOK)
		env.Courses(t, user.Token).Get("/modules").Expect(http.StatusOK)
	}

	env.AdminCMS(t).Put("/users/"+user.UUID, H{"email": user.Email, "status": "INACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK)

	env.Auth(t, user.Token).Get("/me").Expect(http.StatusUnauthorized)
	env.CMS(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)
	env.Courses(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)

	// Deactivating revokes the sessions, so making the user active again doesn't bring
	// them back: the user logs in again.
	if n := env.Count(t, "SELECT count(*) FROM tokens WHERE user_uuid = $1 AND revoked_at IS NULL", user.UUID); n != 0 {
		t.Fatalf("deactivating revokes every session, %d are left", n)
	}
	env.AdminCMS(t).Put("/users/"+user.UUID, H{"email": user.Email, "status": "ACTIVE", "company_uuid": company.UUID}).Expect(http.StatusOK)
	env.Auth(t, user.Token).Get("/me").Expect(http.StatusUnauthorized)
	env.CMS(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)
	env.Courses(t, user.Token).Get("/modules").Expect(http.StatusUnauthorized)
	fresh := env.Login(t, user.Email, user.Password)
	env.Courses(t, fresh).Get("/modules").Expect(http.StatusOK)

	// Other changes to an active user leave their sessions alone.
	env.AdminCMS(t).Put("/users/"+user.UUID, H{"email": user.Email, "status": "ONBOARDING", "company_uuid": company.UUID, "name_first": "Renamed"}).
		Expect(http.StatusOK)
	env.Courses(t, fresh).Get("/modules").Expect(http.StatusOK)
}

func TestDeletingAUserEndsTheirSessionsEverywhere(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithPermissions(map[string]string{"MODULES": "READ"}), harness.InDepartments(company.DepartmentUUID))
	other := env.Login(t, user.Email, user.Password)

	// Warm every cache, for both sessions.
	for _, token := range []string{user.Token, other} {
		for range 2 {
			env.Auth(t, token).Get("/me").Expect(http.StatusOK)
			env.CMS(t, token).Get("/modules").Expect(http.StatusOK)
			env.Courses(t, token).Get("/modules").Expect(http.StatusOK)
		}
	}

	env.AdminCMS(t).Delete("/users/" + user.UUID).Expect(http.StatusNoContent)

	for _, token := range []string{user.Token, other} {
		env.Auth(t, token).Get("/me").Expect(http.StatusUnauthorized)
		env.Auth(t, token).Get("/sessions").Expect(http.StatusUnauthorized)
		env.CMS(t, token).Get("/modules").Expect(http.StatusUnauthorized)
		env.Courses(t, token).Get("/modules").Expect(http.StatusUnauthorized)
	}
	if n := env.Count(t, "SELECT count(*) FROM tokens WHERE user_uuid = $1", user.UUID); n != 0 {
		t.Fatalf("the sessions of a deleted user are deleted with them, %d are left", n)
	}
	env.Auth(t, "").Post("/login", H{"email": user.Email, "password": user.Password}).Expect(http.StatusUnauthorized)
}

func TestUserFilters(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	cms := env.AdminCMS(t)

	second := harness.Create(t, cms, "/company-departments", H{"name": "Second", "company_uuid": company.UUID}).Str("uuid")
	active := env.NewUser(t, company, harness.WithStatus("ACTIVE"), harness.InDepartments(company.DepartmentUUID), harness.WithoutLogin())
	onboarding := env.NewUser(t, company, harness.WithStatus("ONBOARDING"), harness.InDepartments(second), harness.WithoutLogin())
	inactive := env.NewUser(t, company, harness.WithStatus("INACTIVE"), harness.InDepartments(company.DepartmentUUID, second), harness.WithoutLogin())

	check := func(query string, want ...*harness.User) {
		t.Helper()
		got := cms.Get("/users?" + query).Expect(http.StatusOK).Objects()
		if len(got) != len(want) {
			t.Fatalf("%s: expected %d users, got %v", query, len(want), harness.UUIDs(got))
		}
		for _, user := range want {
			if harness.Find(got, "uuid", user.UUID) == nil {
				t.Fatalf("%s: expected %s in %v", query, user.Email, harness.UUIDs(got))
			}
		}
	}
	check("company_uuid="+company.UUID, active, onboarding, inactive)
	check("company_uuid="+company.UUID+"&status=INACTIVE", inactive)
	check("department_uuid="+company.DepartmentUUID, active, inactive)
	check("department_uuid="+second+"&status=ONBOARDING", onboarding)
	check("department_uuid=" + uuid.NewString())
	cms.Get("/users?status=SLEEPING").Expect(http.StatusUnprocessableEntity)
	cms.Get("/users?company_uuid=nope").Expect(http.StatusUnprocessableEntity)
}

func TestAdminsAreProtectedFromLesserUsers(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	generalAdmin := env.NewUser(t, company, harness.AsGeneralAdmin())
	companyAdmin := env.NewUser(t, company, harness.AsCompanyAdmin())
	manager := env.NewUser(t, company, harness.WithPermissions(map[string]string{"USERS": "WRITE"}))
	colleague := env.NewUser(t, company)

	update := func(token string, target *harness.User) *harness.Response {
		return env.CMS(t, token).Put("/users/"+target.UUID, H{"email": target.Email, "status": "INACTIVE", "company_uuid": company.UUID})
	}

	// A user manager can change ordinary users, but no admins.
	update(manager.Token, companyAdmin).Expect(http.StatusNotFound)
	update(manager.Token, generalAdmin).Expect(http.StatusNotFound)
	env.CMS(t, manager.Token).Delete("/users/" + companyAdmin.UUID).Expect(http.StatusNotFound)
	update(manager.Token, colleague).Expect(http.StatusOK)

	// A company admin can change company admins, but no general admins.
	other := env.NewUser(t, company, harness.AsCompanyAdmin())
	update(companyAdmin.Token, generalAdmin).Expect(http.StatusNotFound)
	env.CMS(t, companyAdmin.Token).Delete("/users/" + generalAdmin.UUID).Expect(http.StatusNotFound)
	update(companyAdmin.Token, other).Expect(http.StatusOK)

	// They can still be read.
	env.CMS(t, manager.Token).Get("/users/" + generalAdmin.UUID).Expect(http.StatusOK)
	env.Auth(t, generalAdmin.Token).Get("/me").Expect(http.StatusOK)

	// A general admin can change anyone.
	update(env.AdminToken(t), generalAdmin).Expect(http.StatusOK)
}

func TestUserDepartments(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)
	user := env.NewUser(t, company)
	stranger := env.NewUser(t, other)

	module := harness.Create(t, cms, "/modules", H{"department_uuid": company.DepartmentUUID, "title": "Visible", "status": "PUBLISHED"}).Str("uuid")
	env.Courses(t, user.Token).Get("/modules/" + module).Expect(http.StatusNotFound)

	link := harness.Create(t, cms, "/user-departments", H{"user_uuid": user.UUID, "department_uuid": company.DepartmentUUID})
	if link.Str("user_uuid") != user.UUID || link.Str("department_uuid") != company.DepartmentUUID {
		t.Fatalf("unexpected membership: %v", link)
	}
	env.Courses(t, user.Token).Get("/modules/" + module).Expect(http.StatusOK)

	path := "/user-departments/" + user.UUID + "/" + company.DepartmentUUID
	got := cms.Get(path).Expect(http.StatusOK).Object()
	if got.Obj("user").Str("uuid") != user.UUID || got.Obj("department").Str("uuid") != company.DepartmentUUID {
		t.Fatalf("a membership embeds the user and department: %v", got)
	}
	if list := cms.Get("/user-departments?department_uuid=" + company.DepartmentUUID).Expect(http.StatusOK).Objects(); len(list) != 1 {
		t.Fatalf("expected one member, got %v", list)
	}

	cms.Post("/user-departments", H{"user_uuid": user.UUID, "department_uuid": company.DepartmentUUID}).ExpectProblem(http.StatusConflict, "user department already exists")
	cms.Post("/user-departments", H{"user_uuid": stranger.UUID, "department_uuid": company.DepartmentUUID}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/user-departments", H{"user_uuid": user.UUID, "department_uuid": other.DepartmentUUID}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/user-departments", H{"user_uuid": uuid.NewString(), "department_uuid": company.DepartmentUUID}).Expect(http.StatusUnprocessableEntity)
	// Not even a general admin can put a user in a department of another company: the
	// user would see that company's courses.
	env.AdminCMS(t).Post("/user-departments", H{"user_uuid": stranger.UUID, "department_uuid": company.DepartmentUUID}).
		ExpectProblem(http.StatusUnprocessableEntity, "the department must belong to the user's company")
	env.Courses(t, stranger.Token).Get("/modules/" + module).Expect(http.StatusNotFound)
	cms.Get("/user-departments/" + stranger.UUID + "/" + other.DepartmentUUID).Expect(http.StatusNotFound)
	// Memberships can't be changed, only removed and created.
	expectNoSuchMethod(t, cms.Put(path, H{"user_uuid": user.UUID, "department_uuid": company.DepartmentUUID}))

	cms.Delete(path).Expect(http.StatusNoContent)
	cms.Get(path).ExpectProblem(http.StatusNotFound, "user department not found")
	cms.Delete(path).Expect(http.StatusNotFound)
	env.Courses(t, user.Token).Get("/modules/" + module).Expect(http.StatusNotFound)

	// A removed membership can be created again.
	harness.Create(t, cms, "/user-departments", H{"user_uuid": user.UUID, "department_uuid": company.DepartmentUUID})
	env.Courses(t, user.Token).Get("/modules/" + module).Expect(http.StatusOK)
}

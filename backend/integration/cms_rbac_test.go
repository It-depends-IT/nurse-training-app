package integration

import (
	"backend/integration/harness"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// cmsResources maps every CMS collection to the permission resource that guards it.
var cmsResources = map[string]string{
	"/users":                    "USERS",
	"/company-departments":      "DEPARTMENTS",
	"/user-departments":         "USER_DEPARTMENTS",
	"/modules":                  "MODULES",
	"/theories":                 "THEORIES",
	"/cases":                    "CASES",
	"/terms":                    "TERMS",
	"/questions":                "QUESTIONS",
	"/options":                  "OPTIONS",
	"/user-case-progress":       "USER_CASE_PROGRESS",
	"/assets":                   "ASSETS",
	"/company-brandings":        "COMPANY_BRANDING",
	"/course-reminder-settings": "COURSE_REMINDERS",
}

// rowPath is the path of a row that doesn't exist, below a collection. Memberships and
// progress are keyed by a user and a department or case.
func rowPath(collection string) string {
	if collection == "/user-departments" || collection == "/user-case-progress" {
		return "/" + uuid.NewString() + "/" + uuid.NewString()
	}
	return "/" + uuid.NewString()
}

func TestCMSRequiresAuthentication(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	api := env.CMS(t, "")

	paths := []string{"/companies"}
	for path := range cmsResources {
		paths = append(paths, path)
	}
	for _, path := range paths {
		id := rowPath(path)
		api.Get(path).ExpectProblem(http.StatusUnauthorized, "not authenticated")
		api.Get(path + id).Expect(http.StatusUnauthorized)
		api.Post(path, H{}).Expect(http.StatusUnauthorized)
		api.Delete(path + id).Expect(http.StatusUnauthorized)
	}
}

func TestCMSPermissionMatrix(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	nobody := env.NewUser(t, company)

	for path, resource := range cmsResources {
		t.Run(resource, func(t *testing.T) {
			t.Parallel()
			reader := env.NewUser(t, company, harness.WithPermissions(map[string]string{resource: "READ"}))
			writer := env.NewUser(t, company, harness.WithPermissions(map[string]string{resource: "WRITE"}))
			id := rowPath(path)

			// Without the permission every method is forbidden, before the body or the
			// row is looked at.
			cms := env.CMS(t, nobody.Token)
			cms.Get(path).ExpectProblem(http.StatusForbidden, "insufficient permissions")
			cms.Get(path + id).Expect(http.StatusForbidden)
			cms.Post(path, H{}).Expect(http.StatusForbidden)
			if path != "/user-departments" {
				cms.Put(path+id, H{}).Expect(http.StatusForbidden)
			}
			cms.Delete(path + id).Expect(http.StatusForbidden)

			// Read access reads, but doesn't write.
			cms = env.CMS(t, reader.Token)
			cms.Get(path).Expect(http.StatusOK)
			cms.Post(path, H{}).ExpectProblem(http.StatusForbidden, "insufficient permissions")
			if path != "/user-departments" {
				cms.Put(path+id, H{}).Expect(http.StatusForbidden)
			}
			cms.Delete(path + id).Expect(http.StatusForbidden)

			// Write access includes read access.
			cms = env.CMS(t, writer.Token)
			cms.Get(path).Expect(http.StatusOK)
			if res := cms.Delete(path + id); res.StatusCode != http.StatusNotFound && res.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("a writer deleting a missing row gets 404, got %s", res)
			}

			// A permission for another resource doesn't help.
			other := "TERMS"
			if resource == other {
				other = "CASES"
			}
			unrelated := env.NewUser(t, company, harness.WithPermissions(map[string]string{other: "WRITE"}))
			env.CMS(t, unrelated.Token).Get(path).Expect(http.StatusForbidden)
		})
	}
}

func TestCompaniesAreForGeneralAdminsOnly(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)

	companyAdmin := env.NewUser(t, company, harness.AsCompanyAdmin())
	everything := map[string]string{}
	for _, resource := range cmsResources {
		everything[resource] = "WRITE"
	}
	everything["ROLES"] = "WRITE"
	powerful := env.NewUser(t, company, harness.WithPermissions(everything))

	for _, user := range []*harness.User{companyAdmin, powerful} {
		cms := env.CMS(t, user.Token)
		cms.Get("/companies").ExpectProblem(http.StatusForbidden, "insufficient permissions")
		cms.Get("/companies/" + company.UUID).Expect(http.StatusForbidden)
		cms.Post("/companies", H{"name": "Mine"}).Expect(http.StatusForbidden)
		cms.Put("/companies/"+company.UUID, H{"name": "Mine"}).Expect(http.StatusForbidden)
		cms.Delete("/companies/" + company.UUID).Expect(http.StatusForbidden)
	}

	generalAdmin := env.NewUser(t, company, harness.AsGeneralAdmin())
	env.CMS(t, generalAdmin.Token).Get("/companies/" + company.UUID).Expect(http.StatusOK)
}

func TestCompanyAdminHasEveryPermissionInOwnCompanyOnly(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	for path := range cmsResources {
		cms.Get(path).Expect(http.StatusOK)
	}

	// Lists only hold rows of the own company.
	strangers := env.NewUser(t, other)
	users := cms.Get("/users").Expect(http.StatusOK).Objects()
	if harness.Find(users, "uuid", strangers.UUID) != nil {
		t.Fatal("a company admin must not see users of another company")
	}
	for _, user := range users {
		if user.Str("company_uuid") != company.UUID {
			t.Fatalf("unexpected user of another company: %v", user)
		}
	}
	departments := cms.Get("/company-departments").Expect(http.StatusOK).Objects()
	if len(departments) != 1 || departments[0].Str("uuid") != company.DepartmentUUID {
		t.Fatalf("expected only the own department, got %v", departments)
	}
	// Filtering on another company gives nothing, not an error.
	if got := cms.Get("/users?company_uuid=" + other.UUID).Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("expected no users, got %v", got)
	}
}

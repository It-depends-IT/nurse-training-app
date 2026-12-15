package integration

import (
	"backend/integration/harness"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/uuid"
)

// content is a module with a theory and a case with a question, an option and a term,
// created by a company admin.
type content struct {
	company  harness.Company
	cms      harness.API
	module   string
	theory   string
	caseId   string
	question string
	option   string
	term     string
}

func newContent(t *testing.T, env *harness.Env) content {
	t.Helper()
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	c := content{company: company, cms: cms}
	c.module = harness.Create(t, cms, "/modules", H{"department_uuid": company.DepartmentUUID, "title": "Module"}).Str("uuid")
	c.theory = harness.Create(t, cms, "/theories", H{"module_uuid": c.module, "name": "Theory", "sort_index": 0}).Str("uuid")
	c.caseId = harness.Create(t, cms, "/cases", H{"module_uuid": c.module, "name": "Case", "type": "CASE", "sort_index": 0}).Str("uuid")
	c.question = harness.Create(t, cms, "/questions", H{"case_uuid": c.caseId, "type": "MULTIPLE_CHOICE", "option_sort_type": "INDEX"}).Str("uuid")
	c.option = harness.Create(t, cms, "/options", H{"question_uuid": c.question, "is_correct": true, "ends_case": true, "text": "Yes", "sort_index": 0}).Str("uuid")
	c.term = harness.Create(t, cms, "/terms", H{"case_uuid": c.caseId, "term": "CPR", "description": "Cardiopulmonary resuscitation"}).Str("uuid")
	return c
}

func TestContentStatus(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)
	cms := c.cms

	// New content is a concept.
	for path, id := range map[string]string{"/modules/": c.module, "/theories/": c.theory, "/cases/": c.caseId} {
		if got := cms.Get(path + id).Expect(http.StatusOK).Object().Str("status"); got != "CONCEPT" {
			t.Fatalf("%s is created as CONCEPT, got %s", path, got)
		}
	}

	// An update without a status keeps it; with one it changes it.
	cms.Put("/modules/"+c.module, H{"department_uuid": c.company.DepartmentUUID, "title": "Published", "status": "PUBLISHED"}).Expect(http.StatusOK)
	updated := cms.Put("/modules/"+c.module, H{"department_uuid": c.company.DepartmentUUID, "title": "Renamed"}).Expect(http.StatusOK).Object()
	if updated.Str("status") != "PUBLISHED" || updated.Str("title") != "Renamed" {
		t.Fatalf("an update without a status keeps the status: %v", updated)
	}
	cms.Put("/theories/"+c.theory, H{"module_uuid": c.module, "name": "Theory", "sort_index": 0, "status": "PUBLISHED"}).Expect(http.StatusOK)
	if got := cms.Put("/theories/"+c.theory, H{"module_uuid": c.module, "name": "Theory 2", "sort_index": 1}).Expect(http.StatusOK).Object(); got.Str("status") != "PUBLISHED" {
		t.Fatalf("an update without a status keeps the status: %v", got)
	}

	// ARCHIVED can't be set: deleting archives.
	cms.Post("/modules", H{"department_uuid": c.company.DepartmentUUID, "title": "Archived", "status": "ARCHIVED"}).Expect(http.StatusUnprocessableEntity)
	cms.Put("/cases/"+c.caseId, H{"module_uuid": c.module, "type": "CASE", "sort_index": 0, "status": "ARCHIVED"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/theories", H{"module_uuid": c.module, "sort_index": 0, "status": "DRAFT"}).Expect(http.StatusUnprocessableEntity)

	// Filter by status.
	if got := cms.Get("/modules?status=PUBLISHED").Expect(http.StatusOK).Objects(); len(got) != 1 || got[0].Str("uuid") != c.module {
		t.Fatalf("expected the published module, got %v", got)
	}
	if got := cms.Get("/modules?status=CONCEPT").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("expected no concept modules, got %v", got)
	}
}

func TestDeletingContentArchivesItAndEverythingBelow(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)
	cms := c.cms

	cms.Delete("/modules/" + c.module).Expect(http.StatusNoContent)
	cms.Delete("/modules/"+c.module).ExpectProblem(http.StatusNotFound, "module not found")

	for path, id := range map[string]string{
		"/modules/": c.module, "/theories/": c.theory, "/cases/": c.caseId,
		"/questions/": c.question, "/options/": c.option, "/terms/": c.term,
	} {
		cms.Get(path + id).Expect(http.StatusNotFound)
		cms.Put(path+id, H{}).Expect(http.StatusUnprocessableEntity) // invalid body first
	}
	if got := cms.Get("/modules").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("archived modules aren't listed by default, got %v", got)
	}

	// ?status=ARCHIVED lists them, with the status.
	for path, id := range map[string]string{"/modules": c.module, "/theories": c.theory, "/cases": c.caseId} {
		archived := cms.Get(path + "?status=ARCHIVED").Expect(http.StatusOK).Objects()
		if len(archived) != 1 || archived[0].Str("uuid") != id || archived[0].Str("status") != "ARCHIVED" {
			t.Fatalf("%s?status=ARCHIVED lists the deleted row, got %v", path, archived)
		}
	}

	// Archived content can't be referred to.
	cms.Post("/theories", H{"module_uuid": c.module, "sort_index": 0}).ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")
	cms.Post("/cases", H{"module_uuid": c.module, "type": "CASE", "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/terms", H{"case_uuid": c.caseId, "term": "X"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/questions", H{"case_uuid": c.caseId, "type": "TRUE_FALSE", "option_sort_type": "INDEX"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/options", H{"question_uuid": c.question, "is_correct": true, "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
}

func TestDeletingAQuestionClearsReferencesToIt(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	q1, q2 := training.Case.Questions["q1"], training.Case.Questions["q2"]

	// Delete the start question: the case loses its start question.
	cms.Delete("/questions/" + q1).Expect(http.StatusNoContent)
	if got := cms.Get("/cases/" + training.Case.UUID).Expect(http.StatusOK).Object(); !got.IsNull("start_question_uuid") {
		t.Fatalf("deleting the start question clears start_question_uuid: %v", got)
	}
	cms.Get("/options/" + training.Case.Option("q1", "right")).Expect(http.StatusNotFound)

	// Options pointing at a deleted question lose their next question.
	option := harness.Create(t, cms, "/options", H{"question_uuid": q2, "is_correct": true, "next_question_uuid": q2, "sort_index": 5})
	third := harness.Create(t, cms, "/questions", H{"case_uuid": training.Case.UUID, "type": "TRUE_FALSE", "option_sort_type": "INDEX"}).Str("uuid")
	cms.Put("/options/"+option.Str("uuid"), H{"question_uuid": q2, "is_correct": true, "next_question_uuid": third, "sort_index": 5}).Expect(http.StatusOK)
	cms.Delete("/questions/" + third).Expect(http.StatusNoContent)
	if got := cms.Get("/options/" + option.Str("uuid")).Expect(http.StatusOK).Object(); !got.IsNull("next_question_uuid") {
		t.Fatalf("deleting the next question clears next_question_uuid: %v", got)
	}

	// The trainee can't start a case without a start question.
	env.Courses(t, training.Trainee.Token).Post("/modules/"+training.Module+"/cases/"+training.Case.UUID+"/start", nil).
		ExpectProblem(http.StatusConflict, "case has no start question")
}

func TestContentIsIsolatedBetweenCompanies(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	mine := newContent(t, env)
	theirs := newContent(t, env)
	cms := mine.cms

	// Their rows don't exist for me.
	for path, id := range map[string]string{
		"/modules/": theirs.module, "/theories/": theirs.theory, "/cases/": theirs.caseId,
		"/questions/": theirs.question, "/options/": theirs.option, "/terms/": theirs.term,
	} {
		cms.Get(path + id).Expect(http.StatusNotFound)
		cms.Delete(path + id).Expect(http.StatusNotFound)
	}
	cms.Get("/cases/" + theirs.caseId + "/complete").Expect(http.StatusNotFound)
	cms.Get("/questions/" + theirs.question + "/complete").Expect(http.StatusNotFound)

	for path, list := range map[string]string{"/modules": mine.module, "/theories": mine.theory, "/cases": mine.caseId, "/questions": mine.question, "/options": mine.option, "/terms": mine.term} {
		got := cms.Get(path).Expect(http.StatusOK).Objects()
		if len(got) != 1 || got[0].Str("uuid") != list {
			t.Fatalf("%s lists only the own row, got %v", path, harness.UUIDs(got))
		}
	}

	// Updating their rows is not found, even with references to my rows.
	cms.Put("/modules/"+theirs.module, H{"department_uuid": mine.company.DepartmentUUID, "title": "Stolen"}).Expect(http.StatusNotFound)
	cms.Put("/terms/"+theirs.term, H{"case_uuid": mine.caseId, "term": "Stolen"}).Expect(http.StatusNotFound)

	// My rows can't refer to their rows, on create or on update.
	cms.Post("/modules", H{"department_uuid": theirs.company.DepartmentUUID, "title": "Planted"}).ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")
	cms.Post("/theories", H{"module_uuid": theirs.module, "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/cases", H{"module_uuid": theirs.module, "type": "CASE", "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/questions", H{"case_uuid": theirs.caseId, "type": "TRUE_FALSE", "option_sort_type": "INDEX"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/options", H{"question_uuid": theirs.question, "is_correct": true, "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/terms", H{"case_uuid": theirs.caseId, "term": "Planted"}).Expect(http.StatusUnprocessableEntity)
	cms.Put("/theories/"+mine.theory, H{"module_uuid": theirs.module, "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
	cms.Put("/options/"+mine.option, H{"question_uuid": mine.question, "is_correct": true, "next_question_uuid": theirs.question, "sort_index": 0}).
		Expect(http.StatusUnprocessableEntity)
	cms.Put("/cases/"+mine.caseId, H{"module_uuid": mine.module, "type": "CASE", "sort_index": 0, "start_question_uuid": theirs.question}).
		Expect(http.StatusUnprocessableEntity)

	// Their rows are unchanged.
	if got := env.AdminCMS(t).Get("/modules/" + theirs.module).Expect(http.StatusOK).Object(); got.Str("title") != "Module" {
		t.Fatalf("another company's module must not change: %v", got)
	}
}

func TestContentValidation(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)
	cms := c.cms
	other := harness.Create(t, cms, "/cases", H{"module_uuid": c.module, "type": "CASE", "sort_index": 1}).Str("uuid")
	otherQuestion := harness.Create(t, cms, "/questions", H{"case_uuid": other, "type": "TRUE_FALSE", "option_sort_type": "INDEX"}).Str("uuid")

	cms.Post("/modules", H{"department_uuid": c.company.DepartmentUUID, "estimated_study_time": -1}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/theories", H{"module_uuid": c.module, "sort_index": 0, "estimated_study_time": -5}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/cases", H{"module_uuid": c.module, "type": "QUIZ", "sort_index": 0}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/questions", H{"case_uuid": c.caseId, "type": "ESSAY", "option_sort_type": "INDEX"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/questions", H{"case_uuid": c.caseId, "type": "TRUE_FALSE", "option_sort_type": "ALPHABETICAL"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/modules", H{"title": "No department"}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/modules", harness.RawBody{ContentType: "application/json", Data: []byte(`[]`)}).Expect(http.StatusUnprocessableEntity)
	cms.Get("/cases?type=QUIZ").Expect(http.StatusUnprocessableEntity)
	cms.Get("/modules?status=DELETED").Expect(http.StatusUnprocessableEntity)
	cms.Get("/modules/"+uuid.NewString()).ExpectProblem(http.StatusNotFound, "module not found")

	// Start and next questions must be questions of the same case.
	cms.Put("/cases/"+c.caseId, H{"module_uuid": c.module, "type": "CASE", "sort_index": 0, "start_question_uuid": otherQuestion}).
		ExpectProblem(http.StatusUnprocessableEntity, "the start question must be a question of this case")
	cms.Post("/cases", H{"module_uuid": c.module, "type": "CASE", "sort_index": 0, "start_question_uuid": c.question}).
		ExpectProblem(http.StatusUnprocessableEntity, "the start question must be a question of this case")
	cms.Put("/options/"+c.option, H{"question_uuid": c.question, "is_correct": true, "next_question_uuid": otherQuestion, "sort_index": 0}).
		ExpectProblem(http.StatusUnprocessableEntity, "the next question must be a question of the same case")
	cms.Post("/options", H{"question_uuid": c.question, "is_correct": true, "next_question_uuid": uuid.NewString(), "sort_index": 1}).
		Expect(http.StatusUnprocessableEntity)
	cms.Put("/cases/"+c.caseId, H{"module_uuid": c.module, "type": "CASE", "sort_index": 0, "start_question_uuid": c.question}).Expect(http.StatusOK)

	// Type and option order can change.
	cms.Put("/questions/"+c.question, H{"case_uuid": c.caseId, "type": "MULTIPLE_ANSWER", "option_sort_type": "RANDOM"}).Expect(http.StatusOK)
}

func TestCaseListFiltersAndSorting(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)
	cms := c.cms
	cms.Delete("/cases/" + c.caseId).Expect(http.StatusNoContent)

	create := func(name, kind string, minutes, sortIndex int) string {
		return harness.Create(t, cms, "/cases", H{"module_uuid": c.module, "name": name, "type": kind, "estimated_study_time": minutes, "sort_index": sortIndex}).Str("uuid")
	}
	bravo := create("Bravo", "CASE", 10, 2)
	alpha := create("Alpha", "TEST", 30, 3)
	charlie := create("Charlie", "CASE", 20, 1)

	order := func(query string, want ...string) {
		t.Helper()
		got := harness.UUIDs(cms.Get("/cases?module_uuid=" + c.module + query).Expect(http.StatusOK).Objects())
		if len(got) != len(want) {
			t.Fatalf("%s: expected %v, got %v", query, want, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: expected %v, got %v", query, want, got)
			}
		}
	}
	order("", charlie, bravo, alpha)
	order("&sortBy=name", alpha, bravo, charlie)
	order("&sortBy=name&sortOrder=desc", charlie, bravo, alpha)
	order("&sortBy=estimated_study_time&sortOrder=desc", alpha, charlie, bravo)
	order("&sortOrder=desc", alpha, bravo, charlie)
	order("&type=CASE", charlie, bravo)
	order("&type=TEST", alpha)
	// Unknown sort fields fall back to sort_index, and can't inject SQL.
	order("&sortBy="+url.QueryEscape("uuid; DROP TABLE cases"), charlie, bravo, alpha)
	order("&sortOrder=sideways", charlie, bravo, alpha)
}

func TestCreatingACaseWithItsModuleAndStartQuestion(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	// module_uuid is required by the schema even with a nested module, which replaces it.
	created := harness.Create(t, cms, "/cases/complete", H{
		"name": "Nested", "type": "CASE", "sort_index": 0, "module_uuid": uuid.Nil.String(),
		"module":         H{"department_uuid": company.DepartmentUUID, "title": "Nested module"},
		"start_question": H{"case_uuid": uuid.NewString(), "type": "TRUE_FALSE", "option_sort_type": "INDEX", "description": "First"},
	})
	if created.IsNull("start_question_uuid") || created.Str("module_uuid") == "" {
		t.Fatalf("the case gets the new module and start question: %v", created)
	}
	if got := cms.Get("/questions/" + created.Str("start_question_uuid")).Expect(http.StatusOK).Object(); got.Str("case_uuid") != created.Str("uuid") {
		t.Fatalf("the start question belongs to the new case: %v", got)
	}
	if got := cms.Get("/modules/" + created.Str("module_uuid")).Expect(http.StatusOK).Object(); got.Str("title") != "Nested module" {
		t.Fatalf("unexpected module: %v", got)
	}

	// Without a module or module_uuid there is nothing to put the case in.
	cms.Post("/cases/complete", H{"name": "Nowhere", "type": "CASE", "sort_index": 0, "module_uuid": uuid.Nil.String()}).Expect(http.StatusUnprocessableEntity)

	// Creating the nested rows needs permission for them, and nothing is left behind.
	caseWriter := env.NewUser(t, company, harness.WithPermissions(map[string]string{"CASES": "WRITE", "MODULES": "READ", "QUESTIONS": "READ"}))
	writer := env.CMS(t, caseWriter.Token)
	title := harness.Unique("forbidden")
	writer.Post("/cases/complete", H{"name": "x", "type": "CASE", "sort_index": 0, "module_uuid": uuid.Nil.String(), "module": H{"department_uuid": company.DepartmentUUID, "title": title}}).
		ExpectProblem(http.StatusForbidden, "insufficient permissions to create modules")
	writer.Post("/cases/complete", H{"name": "x", "type": "CASE", "sort_index": 0, "module_uuid": created.Str("module_uuid"),
		"start_question": H{"case_uuid": uuid.NewString(), "type": "TRUE_FALSE", "option_sort_type": "INDEX"}}).
		ExpectProblem(http.StatusForbidden, "insufficient permissions to create questions")
	if n := env.Count(t, "SELECT count(*) FROM modules WHERE title = $1", title); n != 0 {
		t.Fatalf("a rejected request must not create a module, found %d", n)
	}
	// A failing part rolls the whole request back.
	writer.Post("/cases/complete", H{"name": "x", "type": "CASE", "sort_index": 0, "module_uuid": uuid.NewString()}).Expect(http.StatusUnprocessableEntity)
	other := env.NewCompany(t)
	before := env.Count(t, "SELECT count(*) FROM modules WHERE department_uuid = $1", other.DepartmentUUID)
	cms.Post("/cases/complete", H{"name": "x", "type": "CASE", "sort_index": 0, "module_uuid": uuid.Nil.String(), "module": H{"department_uuid": other.DepartmentUUID, "title": "Planted"}}).
		Expect(http.StatusUnprocessableEntity)
	if after := env.Count(t, "SELECT count(*) FROM modules WHERE department_uuid = $1", other.DepartmentUUID); after != before {
		t.Fatal("a module must not be created in another company")
	}
}

func TestRelationsAreOnlyEmbeddedWithPermission(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)

	casesOnly := env.NewUser(t, c.company, harness.WithPermissions(map[string]string{"CASES": "READ"}))
	got := env.CMS(t, casesOnly.Token).Get("/cases/" + c.caseId).Expect(http.StatusOK).Object()
	if got.Has("module") {
		t.Fatalf("a user without module access gets no embedded module: %v", got)
	}

	withModules := env.NewUser(t, c.company, harness.WithPermissions(map[string]string{"CASES": "READ", "MODULES": "READ"}))
	got = env.CMS(t, withModules.Token).Get("/cases/" + c.caseId).Expect(http.StatusOK).Object()
	if got.Obj("module").Str("uuid") != c.module {
		t.Fatalf("a user with module access gets the module embedded: %v", got)
	}
}

package integration

import (
	"backend/integration/harness"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// completeBody turns GET /cases/{id}/complete into a PUT body.
func completeBody(complete harness.Object) H {
	body := H{}
	for key, value := range complete {
		body[key] = value
	}
	return body
}

// option is an option for /questions/complete, which takes the stored option model:
// every field is required.
func option(id, text string, correct bool, sortIndex int, extra H) H {
	body := H{
		"uuid": id, "question_uuid": uuid.Nil.String(), "next_question_uuid": nil, "ends_case": false,
		"is_correct": correct, "explanation": nil, "text": text, "image_uuid": nil, "sort_index": sortIndex,
	}
	for key, value := range extra {
		body[key] = value
	}
	return body
}

func TestCompleteCaseUpdate(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	path := "/cases/" + training.Case.UUID + "/complete"

	complete := cms.Get(path).Expect(http.StatusOK).Object()
	if len(complete.List("questions")) != 2 || len(complete.List("terms")) != 2 || complete.Str("start_question_uuid") != training.Case.Questions["q1"] {
		t.Fatalf("unexpected complete case: %v", complete)
	}

	// The trainee is busy with the second question.
	courses := env.Courses(t, training.Trainee.Token)
	casePath := "/modules/" + training.Module + "/cases/" + training.Case.UUID
	courses.Post(casePath+"/start", nil).Expect(http.StatusOK)
	courses.Post(casePath+"/questions/"+training.Case.Questions["q1"]+"/submit", H{"option_uuid": training.Case.Option("q1", "right")}).Expect(http.StatusOK)

	// Keep q1 and q2 with their UUIDs, drop the wrong option of q1, add a question
	// that q2's true option leads to, drop one term and add one.
	// Questions come in no particular order.
	q1 := harness.Find(complete.List("questions"), "description", "q1")
	q2 := harness.Find(complete.List("questions"), "description", "q2")
	newQuestion := uuid.NewString()
	body := completeBody(complete)
	body["name"] = "Edited"
	body["questions"] = []H{
		{"uuid": q1.Str("uuid"), "description": "q1 edited", "type": "MULTIPLE_CHOICE", "option_sort_type": "INDEX", "options": []H{
			{"uuid": training.Case.Option("q1", "right"), "text": "right", "is_correct": true, "next_question_uuid": q2.Str("uuid"), "sort_index": 0},
		}},
		{"uuid": q2.Str("uuid"), "description": "q2", "type": "TRUE_FALSE", "option_sort_type": "INDEX", "options": []H{
			{"uuid": training.Case.Option("q2", "true"), "text": "true", "is_correct": true, "next_question_uuid": newQuestion, "sort_index": 0},
			{"uuid": training.Case.Option("q2", "false"), "text": "false", "is_correct": false, "sort_index": 1},
		}},
		{"uuid": newQuestion, "description": "q3", "type": "TRUE_FALSE", "option_sort_type": "RANDOM", "options": []H{
			{"text": "done", "is_correct": true, "ends_case": true, "sort_index": 0},
		}},
	}
	body["terms"] = []H{
		{"uuid": complete.List("terms")[0].Str("uuid"), "term": "Kept", "description": "kept"},
		{"term": "New", "description": "new"},
	}
	updated := cms.Put(path, body).Expect(http.StatusOK).Object()

	questions := updated.List("questions")
	if updated.Str("name") != "Edited" || len(questions) != 3 || len(updated.List("terms")) != 2 {
		t.Fatalf("unexpected update: %v", updated)
	}
	editedQ1 := harness.Find(questions, "uuid", q1.Str("uuid"))
	editedQ2 := harness.Find(questions, "uuid", q2.Str("uuid"))
	if editedQ1 == nil || editedQ2 == nil || editedQ1.Str("description") != "q1 edited" {
		t.Fatalf("existing questions keep their UUID: %v", questions)
	}
	third := harness.Find(questions, "description", "q3")
	if third == nil || third.Str("uuid") == newQuestion {
		t.Fatalf("a new question gets a generated UUID, not the temporary one: %v", questions)
	}
	if next := harness.Find(editedQ2.List("options"), "text", "true").Str("next_question_uuid"); next != third.Str("uuid") {
		t.Fatalf("references to the temporary UUID point at the new question, got %s", next)
	}
	if len(editedQ1.List("options")) != 1 {
		t.Fatalf("left out options are deleted: %v", editedQ1)
	}
	cms.Get("/options/" + training.Case.Option("q1", "wrong")).Expect(http.StatusNotFound)
	if harness.Find(updated.List("terms"), "uuid", complete.List("terms")[0].Str("uuid")) == nil {
		t.Fatalf("a kept term keeps its UUID: %v", updated.List("terms"))
	}

	// The trainee is still at q2, and can now continue to q3.
	current := courses.Get(casePath + "/questions/current").Expect(http.StatusOK).Object()
	if current.Str("uuid") != q2.Str("uuid") {
		t.Fatalf("the trainee's progress is kept, got %v", current)
	}
	result := courses.Post(casePath+"/questions/"+q2.Str("uuid")+"/submit", H{"option_uuid": training.Case.Option("q2", "true")}).Expect(http.StatusOK).Object()
	if result.Obj("next_question").Str("uuid") != third.Str("uuid") {
		t.Fatalf("expected q3 next, got %v", result)
	}
}

func TestCompleteCaseUpdateRejections(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	other := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	path := "/cases/" + training.Case.UUID + "/complete"
	complete := cms.Get(path).Expect(http.StatusOK).Object()

	put := func(mutate func(H)) *harness.Response {
		body := completeBody(cms.Get(path).Expect(http.StatusOK).Object())
		mutate(body)
		return cms.Put(path, body)
	}
	q1 := harness.Find(complete.List("questions"), "description", "q1")

	// The same UUID twice.
	put(func(body H) {
		body["questions"] = []harness.Object{q1, q1}
	}).ExpectProblem(http.StatusUnprocessableEntity, "a uuid can only be used for one question, option or term")
	put(func(body H) {
		body["terms"] = []H{{"uuid": q1.Str("uuid"), "term": "Clash"}}
	}).ExpectProblem(http.StatusUnprocessableEntity, "a uuid can only be used for one question, option or term")

	// References outside the request.
	put(func(body H) { body["start_question_uuid"] = uuid.NewString() }).
		ExpectProblem(http.StatusUnprocessableEntity, "the start question must be a question of this case")
	put(func(body H) {
		question := harness.Object{}
		for k, v := range q1 {
			question[k] = v
		}
		question["options"] = []H{{"text": "away", "is_correct": true, "next_question_uuid": other.Case.Questions["q1"], "sort_index": 0}}
		body["questions"] = []harness.Object{question}
		body["start_question_uuid"] = q1.Str("uuid")
	}).ExpectProblem(http.StatusUnprocessableEntity, "the next question must be a question of the same case")
	put(func(body H) { body["questions"] = nil }).Expect(http.StatusUnprocessableEntity)
	put(func(body H) { body["module_uuid"] = other.Module }).Expect(http.StatusUnprocessableEntity)
	put(func(body H) { body["status"] = "ARCHIVED" }).Expect(http.StatusUnprocessableEntity)

	// UUIDs of another case's rows create new rows, and leave that case alone.
	put(func(body H) {
		body["questions"] = []H{{"uuid": other.Case.Questions["q1"], "description": "copy", "type": "TRUE_FALSE", "option_sort_type": "INDEX", "options": []H{
			{"uuid": other.Case.Option("q1", "right"), "text": "copy", "is_correct": true, "ends_case": true, "sort_index": 0},
		}}}
		body["start_question_uuid"] = other.Case.Questions["q1"]
	}).Expect(http.StatusOK)
	theirs := env.CMS(t, other.Admin.Token).Get("/cases/" + other.Case.UUID + "/complete").Expect(http.StatusOK).Object()
	if len(theirs.List("questions")) != 2 || harness.Find(theirs.List("questions"), "uuid", other.Case.Questions["q1"]).Str("description") != "q1" {
		t.Fatalf("another case must not change: %v", theirs)
	}
	mine := cms.Get(path).Expect(http.StatusOK).Object()
	if len(mine.List("questions")) != 1 || mine.List("questions")[0].Str("uuid") == other.Case.Questions["q1"] {
		t.Fatal("a question of another case must not be taken over")
	}

	// A case of another company.
	cms.Get("/cases/"+other.Case.UUID+"/complete").ExpectProblem(http.StatusNotFound, "case not found")
	cms.Put("/cases/"+other.Case.UUID+"/complete", completeBody(complete)).Expect(http.StatusNotFound)
}

func TestCompleteCaseNeedsContentPermissions(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	path := "/cases/" + training.Case.UUID + "/complete"
	complete := env.CMS(t, training.Admin.Token).Get(path).Expect(http.StatusOK).Object()

	for _, missing := range []string{"QUESTIONS", "OPTIONS", "TERMS"} {
		permissions := map[string]string{"CASES": "WRITE", "QUESTIONS": "WRITE", "OPTIONS": "WRITE", "TERMS": "WRITE"}
		permissions[missing] = "READ"
		user := env.NewUser(t, training.Company, harness.WithPermissions(permissions))
		cms := env.CMS(t, user.Token)
		cms.Get(path).Expect(http.StatusOK)
		cms.Put(path, completeBody(complete)).ExpectProblem(http.StatusForbidden, "insufficient permissions to update questions, options and terms")

		delete(permissions, missing)
		blind := env.NewUser(t, training.Company, harness.WithPermissions(permissions))
		env.CMS(t, blind.Token).Get(path).ExpectProblem(http.StatusForbidden, "insufficient permissions to read questions, options and terms")
	}
}

func TestQuestionComplete(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)
	cms := c.cms

	created := harness.Create(t, cms, "/questions/complete", H{
		"uuid": uuid.Nil.String(), "case_uuid": c.caseId, "description": "Pick", "type": "MULTIPLE_ANSWER", "option_sort_type": "RANDOM",
		"options": []H{
			option(uuid.Nil.String(), "A", true, 0, nil),
			option(uuid.Nil.String(), "B", false, 1, H{"explanation": "No"}),
		},
	})
	id := created.Str("uuid")
	stored := cms.Get("/questions/" + id + "/complete").Expect(http.StatusOK).Object()
	options := stored.List("options")
	if stored.Str("type") != "MULTIPLE_ANSWER" || len(options) != 2 {
		t.Fatalf("unexpected question: %v", stored)
	}
	for _, option := range options {
		if option.Str("question_uuid") != id {
			t.Fatalf("options belong to the question: %v", option)
		}
	}

	// Update: keep A, drop B, add C.
	a := harness.Find(options, "text", "A")
	updated := cms.Put("/questions/"+id+"/complete", H{
		"uuid": id, "case_uuid": c.caseId, "type": "MULTIPLE_ANSWER", "option_sort_type": "INDEX",
		"options": []H{
			option(a.Str("uuid"), "A2", true, 0, nil),
			option(uuid.NewString(), "C", false, 1, nil),
		},
	}).Expect(http.StatusOK).Object()
	if got := updated.List("options"); len(got) != 2 || harness.Find(got, "uuid", a.Str("uuid")).Str("text") != "A2" || harness.Find(got, "text", "B") != nil {
		t.Fatalf("options are upserted and left out ones deleted: %v", got)
	}

	cms.Put("/questions/"+id+"/complete", H{
		"uuid": id, "case_uuid": c.caseId, "type": "MULTIPLE_ANSWER", "option_sort_type": "INDEX",
		"options": []H{
			option(a.Str("uuid"), "A", true, 0, nil),
			option(a.Str("uuid"), "A", true, 1, nil),
		},
	}).ExpectProblem(http.StatusUnprocessableEntity, "a uuid can only be used for one question, option or term")

	// Creating options needs write access to options.
	writer := env.NewUser(t, c.company, harness.WithPermissions(map[string]string{"QUESTIONS": "WRITE", "OPTIONS": "READ"}))
	env.CMS(t, writer.Token).Post("/questions/complete", H{"uuid": uuid.Nil.String(), "case_uuid": c.caseId, "type": "TRUE_FALSE", "option_sort_type": "INDEX", "options": []H{}}).
		ExpectProblem(http.StatusForbidden, "insufficient permissions to create options")
}

func TestQuestionCompleteBulkIsAllOrNothing(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	c := newContent(t, env)
	theirs := newContent(t, env)
	cms := c.cms

	before := env.Count(t, "SELECT count(*) FROM questions WHERE case_uuid = $1 AND deleted_at IS NULL", c.caseId)
	cms.Post("/questions/complete/bulk", []H{
		{"uuid": uuid.Nil.String(), "case_uuid": c.caseId, "type": "TRUE_FALSE", "option_sort_type": "INDEX", "options": []H{option(uuid.Nil.String(), "ok", true, 0, nil)}},
		{"uuid": uuid.Nil.String(), "case_uuid": theirs.caseId, "type": "TRUE_FALSE", "option_sort_type": "INDEX", "options": []H{}},
	}).Expect(http.StatusUnprocessableEntity)
	if after := env.Count(t, "SELECT count(*) FROM questions WHERE case_uuid = $1 AND deleted_at IS NULL", c.caseId); after != before {
		t.Fatalf("a failing bulk request must not create any question, %d were created", after-before)
	}

	created := cms.Post("/questions/complete/bulk", []H{
		{"uuid": uuid.Nil.String(), "case_uuid": c.caseId, "description": "one", "type": "TRUE_FALSE", "option_sort_type": "INDEX", "options": []H{option(uuid.Nil.String(), "ok", true, 0, nil)}},
		{"uuid": uuid.Nil.String(), "case_uuid": c.caseId, "description": "two", "type": "MULTIPLE_CHOICE", "option_sort_type": "RANDOM", "options": []H{}},
	}).Expect(http.StatusCreated).Objects()
	if len(created) != 2 || created[0].Str("uuid") == "" || created[0].Str("uuid") == created[1].Str("uuid") {
		t.Fatalf("expected two new questions, got %v", created)
	}
	if got := cms.Get("/questions?case_uuid=" + c.caseId).Expect(http.StatusOK).Objects(); len(got) != before+2 {
		t.Fatalf("expected %d questions, got %d", before+2, len(got))
	}
}

func TestUserCaseProgress(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	other := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	trainee := training.Trainee
	path := "/user-case-progress/" + trainee.UUID + "/" + training.Case.UUID

	created := harness.Create(t, cms, "/user-case-progress", H{"user_uuid": trainee.UUID, "case_uuid": training.Case.UUID})
	if created.Str("status") != "NOT_STARTED" {
		t.Fatalf("progress defaults to NOT_STARTED: %v", created)
	}
	cms.Post("/user-case-progress", H{"user_uuid": trainee.UUID, "case_uuid": training.Case.UUID}).ExpectProblem(http.StatusConflict, "user case progress already exists")

	// Give the trainee more time, at the second question.
	updated := cms.Put(path, H{"status": "EXTENDED", "deadline": "2030-01-01T12:00:00+02:00", "current_question_uuid": training.Case.Questions["q2"], "started_at": "2026-01-01T00:00:00Z"}).
		Expect(http.StatusOK).Object()
	if updated.Str("status") != "EXTENDED" || updated.Str("deadline") != "2030-01-01T10:00:00Z" {
		t.Fatalf("times are stored in UTC: %v", updated)
	}
	current := env.Courses(t, trainee.Token).Get("/modules/" + training.Module + "/cases/" + training.Case.UUID + "/questions/current").Expect(http.StatusOK).Object()
	if current.Str("uuid") != training.Case.Questions["q2"] {
		t.Fatalf("the trainee continues where the admin put them: %v", current)
	}

	cms.Put(path, H{"status": "DOING", "current_question_uuid": other.Case.Questions["q1"]}).
		ExpectProblem(http.StatusUnprocessableEntity, "the current question must be a question of the case")
	cms.Put(path, H{"status": "PAUSED"}).Expect(http.StatusUnprocessableEntity)

	// Users and cases of another company are out of reach.
	cms.Post("/user-case-progress", H{"user_uuid": other.Trainee.UUID, "case_uuid": training.Case.UUID}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/user-case-progress", H{"user_uuid": trainee.UUID, "case_uuid": other.Case.UUID}).Expect(http.StatusUnprocessableEntity)
	cms.Get("/user-case-progress/" + other.Trainee.UUID + "/" + other.Case.UUID).Expect(http.StatusNotFound)

	list := cms.Get("/user-case-progress?user_uuid=" + trainee.UUID + "&status=EXTENDED").Expect(http.StatusOK).Objects()
	if len(list) != 1 {
		t.Fatalf("expected one progress, got %v", list)
	}

	cms.Delete(path).Expect(http.StatusNoContent)
	cms.Get(path).ExpectProblem(http.StatusNotFound, "user case progress not found")
	// The trainee can start over, and a deleted progress can be recreated.
	env.Courses(t, trainee.Token).Post("/modules/"+training.Module+"/cases/"+training.Case.UUID+"/start", nil).Expect(http.StatusOK)
	cms.Delete(path).Expect(http.StatusNoContent)
	harness.Create(t, cms, "/user-case-progress", H{"user_uuid": trainee.UUID, "case_uuid": training.Case.UUID, "status": "COMPLETED"})
}

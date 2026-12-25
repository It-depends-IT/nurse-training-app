package integration

import (
	"backend/integration/harness"
	"bytes"
	"fmt"
	"image/color"
	"net/http"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

const certificateSubject = "Uw certificaat voor "

func casePath(training harness.Training) string {
	return "/modules/" + training.Module + "/cases/" + training.Case.UUID
}

func submit(t *testing.T, api harness.API, training harness.Training, question string, options ...string) *harness.Response {
	t.Helper()
	path := casePath(training) + "/questions/" + training.Case.Questions[question] + "/submit"
	if len(options) == 1 {
		return api.Post(path, H{"option_uuid": training.Case.Option(question, options[0])})
	}
	ids := []string{}
	for _, option := range options {
		ids = append(ids, training.Case.Option(question, option))
	}
	return api.Post(path, H{"option_uuids": ids})
}

func TestCourseVisibility(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	courses := env.Courses(t, training.Trainee.Token)

	concept := harness.Create(t, cms, "/modules", H{"department_uuid": training.Company.DepartmentUUID, "title": "AAA concept"}).Str("uuid")
	archived := harness.Create(t, cms, "/modules", H{"department_uuid": training.Company.DepartmentUUID, "title": "AAA archived", "status": "PUBLISHED"}).Str("uuid")
	cms.Delete("/modules/" + archived).Expect(http.StatusNoContent)
	otherDepartment := harness.Create(t, cms, "/company-departments", H{"name": "Elsewhere", "company_uuid": training.Company.UUID}).Str("uuid")
	elsewhere := harness.Create(t, cms, "/modules", H{"department_uuid": otherDepartment, "title": "AAA elsewhere", "status": "PUBLISHED"}).Str("uuid")
	second := harness.Create(t, cms, "/modules", H{"department_uuid": training.Company.DepartmentUUID, "title": "AAA second", "status": "PUBLISHED"}).Str("uuid")

	modules := courses.Get("/modules").Expect(http.StatusOK).Objects()
	if ids := harness.UUIDs(modules); len(ids) != 2 || ids[0] != second || ids[1] != training.Module {
		t.Fatalf("a trainee sees the published modules of their departments, by title: %v", ids)
	}
	courses.Get("/modules/" + training.Module).Expect(http.StatusOK)
	for _, hidden := range []string{concept, archived, elsewhere, uuid.NewString()} {
		courses.Get("/modules/"+hidden).ExpectProblem(http.StatusNotFound, "module not found")
		// The lists of a hidden module are empty rather than not found.
		for _, list := range []string{"/cases", "/theory"} {
			if got := courses.Get("/modules/" + hidden + list).Expect(http.StatusOK).Objects(); len(got) != 0 {
				t.Fatalf("a hidden module's %s must not be listed: %v", list, got)
			}
		}
	}

	// Cases: published ones only, by sort index, with the trainee's progress.
	harness.BuildCase(t, cms, training.Module, 5, harness.CaseSpec{Status: "CONCEPT"})
	earlier := harness.BuildCase(t, cms, training.Module, -1, harness.StandardCase())
	cases := courses.Get("/modules/" + training.Module + "/cases").Expect(http.StatusOK).Objects()
	if ids := harness.UUIDs(cases); len(ids) != 2 || ids[0] != earlier.UUID || ids[1] != training.Case.UUID {
		t.Fatalf("expected the two published cases by sort index, got %v", ids)
	}
	if progress := cases[0].Obj("progress"); progress.Str("status") != "NOT_STARTED" || progress.Str("user_uuid") != training.Trainee.UUID {
		t.Fatalf("a case that was never started has a NOT_STARTED progress: %v", progress)
	}
	// A case of another module can't be reached through this module.
	courses.Get("/modules/"+second+"/cases/"+training.Case.UUID).ExpectProblem(http.StatusNotFound, "case not found")
	courses.Post("/modules/"+second+"/cases/"+training.Case.UUID+"/start", nil).Expect(http.StatusNotFound)

	// Theory: published ones, by sort index.
	harness.Create(t, cms, "/theories", H{"module_uuid": training.Module, "name": "Draft", "sort_index": 0})
	b := harness.Create(t, cms, "/theories", H{"module_uuid": training.Module, "name": "B", "sort_index": 2, "status": "PUBLISHED"}).Str("uuid")
	a := harness.Create(t, cms, "/theories", H{"module_uuid": training.Module, "name": "A", "sort_index": 1, "status": "PUBLISHED"}).Str("uuid")
	if ids := harness.UUIDs(courses.Get("/modules/" + training.Module + "/theory").Expect(http.StatusOK).Objects()); len(ids) != 2 || ids[0] != a || ids[1] != b {
		t.Fatalf("expected the published theory by sort index, got %v", ids)
	}
	courses.Get("/modules/" + training.Module + "/theory/" + a).Expect(http.StatusOK)
	courses.Get("/modules/" + second + "/theory/" + a).Expect(http.StatusNotFound)

	// A trainee of another company sees none of it.
	stranger := env.NewTraining(t, false).Trainee
	env.Courses(t, stranger.Token).Get("/modules/" + training.Module).Expect(http.StatusNotFound)
	env.Courses(t, stranger.Token).Get(casePath(training)).Expect(http.StatusNotFound)

	// Unpublishing hides it again.
	cms.Put("/modules/"+training.Module, H{"department_uuid": training.Company.DepartmentUUID, "title": "Hidden", "status": "CONCEPT"}).Expect(http.StatusOK)
	courses.Get("/modules/" + training.Module).Expect(http.StatusNotFound)
	courses.Get(casePath(training)).Expect(http.StatusNotFound)
}

func TestCaseHappyPath(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)

	courses.Get(casePath(training)+"/questions/current").ExpectProblem(http.StatusConflict, "case has not been started")

	progress := courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK).Object()
	if progress.Str("status") != "DOING" || progress.Str("current_question_uuid") != training.Case.Questions["q1"] || progress.IsNull("started_at") {
		t.Fatalf("starting puts the trainee at the start question: %v", progress)
	}

	current := courses.Get(casePath(training) + "/questions/current").Expect(http.StatusOK).Object()
	if current.Str("uuid") != training.Case.Questions["q1"] || len(current.List("options")) != 2 {
		t.Fatalf("unexpected current question: %v", current)
	}
	for _, option := range current.List("options") {
		for _, secret := range []string{"is_correct", "explanation", "next_question_uuid", "ends_case"} {
			if option.Has(secret) {
				t.Fatalf("an option must not give away the answer (%s): %v", secret, option)
			}
		}
	}

	// Starting again resumes.
	if again := courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK).Object(); again.Str("started_at") != progress.Str("started_at") {
		t.Fatalf("starting a case in progress resumes it: %v", again)
	}

	// Answering another question than the current one.
	submit(t, courses, training, "q2", "true").ExpectProblem(http.StatusConflict, "question is not the current question of this case")

	first := submit(t, courses, training, "q1", "right").Expect(http.StatusOK).Object()
	if first.Has("correct") || first.Obj("next_question").Str("uuid") != training.Case.Questions["q2"] || first.Obj("progress").Str("status") != "DOING" {
		t.Fatalf("a correct answer moves on to the next question: %v", first)
	}
	submit(t, courses, training, "q1", "right").Expect(http.StatusConflict)

	last := submit(t, courses, training, "q2", "true").Expect(http.StatusOK).Object()
	if !last.Bool("correct") || last.Has("next_question") || last.Has("explanation") ||
		last.Obj("progress").Str("status") != "COMPLETED" || last.Obj("progress").IsNull("completed_at") || !last.Obj("progress").IsNull("current_question_uuid") {
		t.Fatalf("an option that ends the case completes it: %v", last)
	}

	courses.Post(casePath(training)+"/start", nil).ExpectProblem(http.StatusConflict, "case is already completed")
	courses.Get(casePath(training)+"/questions/current").ExpectProblem(http.StatusConflict, "case is already completed")
	submit(t, courses, training, "q2", "true").Expect(http.StatusConflict)
	if got := courses.Get(casePath(training)).Expect(http.StatusOK).Object().Obj("progress").Str("status"); got != "COMPLETED" {
		t.Fatalf("the case shows the completed progress, got %s", got)
	}
}

func TestCaseFailureAndRetry(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)

	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	failed := submit(t, courses, training, "q2", "false").Expect(http.StatusOK).Object()
	if failed.Bool("correct") || !failed.Has("correct") || failed.Str("explanation") != "wrong because q2" || failed.Obj("progress").Str("status") != "FAILED" {
		t.Fatalf("a wrong answer fails the case with its explanation: %v", failed)
	}
	courses.Get(casePath(training)+"/questions/current").ExpectProblem(http.StatusConflict, "case has failed, start it again to retry")
	submit(t, courses, training, "q2", "true").ExpectProblem(http.StatusConflict, "case has failed")

	// Retrying starts at the start question.
	retry := courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK).Object()
	if retry.Str("status") != "DOING" || retry.Str("current_question_uuid") != training.Case.Questions["q1"] {
		t.Fatalf("a failed case starts over: %v", retry)
	}
	if failed := submit(t, courses, training, "q1", "wrong").Expect(http.StatusOK).Object(); failed.Str("explanation") != "wrong because q1" {
		t.Fatalf("expected q1's explanation, got %v", failed)
	}
}

func TestCaseReset(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)

	// Resetting a case that was never started starts it.
	started := courses.Post(casePath(training)+"/reset", nil).Expect(http.StatusOK).Object()
	if started.Str("status") != "DOING" || started.Str("current_question_uuid") != training.Case.Questions["q1"] || started.IsNull("started_at") {
		t.Fatalf("resetting a case that was never started starts it: %v", started)
	}

	// Resetting a case in progress goes back to the start question.
	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	restarted := courses.Post(casePath(training)+"/reset", nil).Expect(http.StatusOK).Object()
	if restarted.Str("status") != "DOING" || restarted.Str("current_question_uuid") != training.Case.Questions["q1"] {
		t.Fatalf("resetting a case in progress goes back to the start question: %v", restarted)
	}
	submit(t, courses, training, "q2", "true").ExpectProblem(http.StatusConflict, "question is not the current question of this case")

	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	submit(t, courses, training, "q2", "true").Expect(http.StatusOK)
	courses.Post(casePath(training)+"/start", nil).ExpectProblem(http.StatusConflict, "case is already completed")

	// A completed case can be reset and done again.
	retry := courses.Post(casePath(training)+"/reset", nil).Expect(http.StatusOK).Object()
	if retry.Str("status") != "DOING" || retry.Str("current_question_uuid") != training.Case.Questions["q1"] || !retry.IsNull("completed_at") ||
		retry.Str("started_at") != started.Str("started_at") {
		t.Fatalf("a completed case starts over: %v", retry)
	}
	if got := courses.Get(casePath(training)).Expect(http.StatusOK).Object().Obj("progress").Str("status"); got != "DOING" {
		t.Fatalf("the case shows the reset progress, got %s", got)
	}
	if current := courses.Get(casePath(training) + "/questions/current").Expect(http.StatusOK).Object(); current.Str("uuid") != training.Case.Questions["q1"] {
		t.Fatalf("the current question is the start question again: %v", current)
	}
	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	if last := submit(t, courses, training, "q2", "true").Expect(http.StatusOK).Object(); last.Obj("progress").Str("status") != "COMPLETED" {
		t.Fatalf("a reset case can be completed again: %v", last)
	}

	// So can a failed one.
	courses.Post(casePath(training)+"/reset", nil).Expect(http.StatusOK)
	submit(t, courses, training, "q1", "wrong").Expect(http.StatusOK)
	if again := courses.Post(casePath(training)+"/reset", nil).Expect(http.StatusOK).Object(); again.Str("status") != "DOING" {
		t.Fatalf("a failed case can be reset: %v", again)
	}

	courses.Post("/modules/"+training.Module+"/cases/"+uuid.NewString()+"/reset", nil).Expect(http.StatusNotFound)
	stranger := env.NewUser(t, training.Company)
	env.Courses(t, stranger.Token).Post(casePath(training)+"/reset", nil).Expect(http.StatusNotFound)
}

func TestSubmitValidation(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	other := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)
	path := casePath(training) + "/questions/" + training.Case.Questions["q1"] + "/submit"

	courses.Post(path, H{"option_uuid": training.Case.Option("q1", "right")}).ExpectProblem(http.StatusConflict, "case has not been started")
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)

	courses.Post(path, H{}).ExpectProblem(http.StatusUnprocessableEntity, "choose at least one option")
	courses.Post(path, H{"option_uuids": []string{}}).ExpectProblem(http.StatusUnprocessableEntity, "choose at least one option")
	courses.Post(path, H{"option_uuid": training.Case.Option("q2", "true")}).ExpectProblem(http.StatusUnprocessableEntity, "option does not belong to this question")
	courses.Post(path, H{"option_uuid": other.Case.Option("q1", "right")}).ExpectProblem(http.StatusUnprocessableEntity, "option does not belong to this question")
	courses.Post(path, H{"option_uuid": uuid.NewString()}).Expect(http.StatusUnprocessableEntity)
	courses.Post(path, H{"option_uuids": []string{training.Case.Option("q1", "right"), training.Case.Option("q1", "wrong")}}).
		ExpectProblem(http.StatusUnprocessableEntity, "this question takes exactly one option")
	courses.Post(path, H{"option_uuid": "nope"}).Expect(http.StatusUnprocessableEntity)

	// None of that counted as an answer, and duplicates count as one option.
	result := courses.Post(path, H{"option_uuids": []string{training.Case.Option("q1", "right"), training.Case.Option("q1", "right")}}).Expect(http.StatusOK).Object()
	if result.Obj("progress").Str("current_question_uuid") != training.Case.Questions["q2"] {
		t.Fatalf("expected to be at q2, got %v", result)
	}
}

func TestMultipleAnswerQuestions(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	built := harness.BuildCase(t, cms, training.Module, 1, harness.CaseSpec{
		Start: "q",
		Questions: []harness.QuestionSpec{{Key: "q", Type: "MULTIPLE_ANSWER", SortType: "INDEX", Options: []harness.OptionSpec{
			{Key: "a", Correct: true, EndsCase: true, Explanation: "a was right too"},
			{Key: "b", Correct: true, Explanation: "b was right too"},
			{Key: "c", Explanation: "c is wrong"},
		}}},
	})
	multi := harness.Training{Company: training.Company, Trainee: training.Trainee, Module: training.Module, Case: built}

	for _, tc := range []struct {
		chosen      []string
		correct     bool
		explanation string
	}{
		{[]string{"a"}, false, "b was right too"},
		{[]string{"a", "b", "c"}, false, "c is wrong"},
		{[]string{"c"}, false, "c is wrong"},
		{[]string{"b", "a"}, true, "a was right too"},
	} {
		courses := env.Courses(t, training.Trainee.Token)
		courses.Post(casePath(multi)+"/start", nil).Expect(http.StatusOK)
		result := submit(t, courses, multi, "q", tc.chosen...).Expect(http.StatusOK).Object()
		if result.Bool("correct") != tc.correct || result.Str("explanation") != tc.explanation {
			t.Fatalf("%v: expected correct=%v explanation=%q, got %v", tc.chosen, tc.correct, tc.explanation, result)
		}
	}
}

func TestRightAnswersGiveFeedback(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	built := harness.BuildCase(t, env.CMS(t, training.Admin.Token), training.Module, 1, harness.CaseSpec{
		Start: "q1",
		Questions: []harness.QuestionSpec{
			{Key: "q1", Type: "MULTIPLE_CHOICE", SortType: "INDEX", Options: []harness.OptionSpec{
				{Key: "right", Correct: true, Next: "q2", Explanation: "right because q1"},
				{Key: "wrong", Explanation: "wrong because q1"},
			}},
			{Key: "q2", Type: "TRUE_FALSE", SortType: "INDEX", Options: []harness.OptionSpec{
				{Key: "true", Correct: true, EndsCase: true, Explanation: "right because q2"},
				{Key: "false"},
			}},
		},
	})
	run := harness.Training{Module: training.Module, Case: built}
	courses := env.Courses(t, training.Trainee.Token)

	courses.Post(casePath(run)+"/start", nil).Expect(http.StatusOK)
	first := submit(t, courses, run, "q1", "right").Expect(http.StatusOK).Object()
	if first.Str("explanation") != "right because q1" || first.Has("correct") || first.Obj("next_question").Str("uuid") != built.Questions["q2"] {
		t.Fatalf("a right answer has feedback while the case continues: %v", first)
	}
	// Feedback on this answer must not give away the next one.
	for _, option := range first.Obj("next_question").List("options") {
		if option.Has("explanation") {
			t.Fatalf("an option must not give away the answer: %v", option)
		}
	}
	last := submit(t, courses, run, "q2", "true").Expect(http.StatusOK).Object()
	if !last.Bool("correct") || last.Str("explanation") != "right because q2" {
		t.Fatalf("the last right answer has feedback too: %v", last)
	}
}

func TestRandomOptionOrder(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	options := []harness.OptionSpec{}
	for i := range 8 {
		options = append(options, harness.OptionSpec{Key: string(rune('a' + i)), Correct: i == 0, EndsCase: i == 0})
	}
	built := harness.BuildCase(t, cms, training.Module, 1, harness.CaseSpec{
		Start:     "q",
		Questions: []harness.QuestionSpec{{Key: "q", Type: "MULTIPLE_CHOICE", SortType: "RANDOM", Options: options}},
	})
	random := harness.Training{Module: training.Module, Case: built}

	// Responses are cached per user, so one trainee keeps the order they got until the
	// cache entry expires. Different trainees get their own shuffle.
	orders := map[string]bool{}
	for range 4 {
		trainee := env.NewUser(t, training.Company, harness.InDepartments(training.Company.DepartmentUUID))
		courses := env.Courses(t, trainee.Token)
		courses.Post(casePath(random)+"/start", nil).Expect(http.StatusOK)
		texts := []string{}
		for _, option := range courses.Get(casePath(random) + "/questions/current").Expect(http.StatusOK).Object().List("options") {
			texts = append(texts, option.Str("text"))
		}
		orders[strings.Join(texts, "")] = true
		sorted := append([]string{}, texts...)
		sort.Strings(sorted)
		if strings.Join(sorted, "") != "abcdefgh" {
			t.Fatalf("a shuffled question still has every option once, got %v", texts)
		}
	}
	if len(orders) < 2 {
		t.Fatalf("8 options in RANDOM order came out the same for 4 trainees: %v", orders)
	}
}

func TestOptionImagesInCourses(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	image := uploadAsset(t, cms, http.MethodPost, "/assets", training.Company.UUID, "", "heart.png", "image/png", pngImage(t, color.White)).
		Expect(http.StatusCreated).Object().Str("uuid")

	optionId := training.Case.Option("q1", "right")
	stored := cms.Get("/options/" + optionId).Expect(http.StatusOK).Object()
	option := H{"question_uuid": stored.Str("question_uuid"), "next_question_uuid": stored["next_question_uuid"], "is_correct": true,
		"text": stored.Str("text"), "sort_index": 0, "image_uuid": image}
	cms.Put("/options/"+optionId, option).Expect(http.StatusOK)

	// Images of another company can't be used.
	theirs := uploadAsset(t, env.AdminCMS(t), http.MethodPost, "/assets", env.NewCompany(t).UUID, "", "x.png", "image/png", pngImage(t, color.Black)).
		Expect(http.StatusCreated).Object().Str("uuid")
	option["image_uuid"] = theirs
	cms.Put("/options/"+optionId, option).Expect(http.StatusUnprocessableEntity)

	courses := env.Courses(t, training.Trainee.Token)
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	got := harness.Find(courses.Get(casePath(training)+"/questions/current").Expect(http.StatusOK).Object().List("options"), "uuid", optionId)
	if got.Obj("image").Str("uuid") != image {
		t.Fatalf("the option has its image: %v", got)
	}
	if got.Obj("image").Has("path") {
		t.Errorf("the image's object key is returned to the trainee: %v", got.Obj("image")["path"])
	}
	// The trainee loads the image from the CDN.
	if status, _, _ := fetch(t, env, got.Obj("image").Str("url")); status != http.StatusOK {
		t.Fatalf("the trainee can load the option image from %q, got %d", got.Obj("image").Str("url"), status)
	}
}

func TestQuestionImages(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)
	image := uploadAsset(t, cms, http.MethodPost, "/assets", training.Company.UUID, "", "ecg.png", "image/png", pngImage(t, color.White)).
		Expect(http.StatusCreated).Object().Str("uuid")
	theirs := uploadAsset(t, env.AdminCMS(t), http.MethodPost, "/assets", env.NewCompany(t).UUID, "", "x.png", "image/png", pngImage(t, color.Black)).
		Expect(http.StatusCreated).Object().Str("uuid")

	questionId := training.Case.Questions["q1"]
	question := func(image any) H {
		return H{"case_uuid": training.Case.UUID, "description": "q1", "type": "MULTIPLE_CHOICE", "option_sort_type": "INDEX", "image_uuid": image}
	}
	complete := func(image any) H {
		body := question(image)
		body["uuid"] = uuid.Nil.String()
		body["options"] = []H{}
		return body
	}
	casePutPath := "/cases/" + training.Case.UUID + "/complete"
	caseBody := func(image any) H {
		body := completeBody(cms.Get(casePutPath).Expect(http.StatusOK).Object())
		harness.Find(harness.Object(body).List("questions"), "uuid", questionId)["image_uuid"] = image
		return body
	}

	created := harness.Create(t, cms, "/questions", question(image))
	if created.Str("image_uuid") != image || created.Obj("image").Str("uuid") != image {
		t.Fatalf("a created question has its image: %v", created)
	}
	extra := harness.Create(t, cms, "/questions/complete", complete(image)).Str("uuid")
	if got := cms.Get("/questions/" + extra + "/complete").Expect(http.StatusOK).Object(); got.Str("image_uuid") != image {
		t.Fatalf("a complete question has its image: %v", got)
	}
	if got := cms.Put("/questions/"+extra+"/complete", complete(nil)).Expect(http.StatusOK).Object(); got.Str("image_uuid") != "" {
		t.Fatalf("an image can be removed: %v", got)
	}
	bulk := cms.Post("/questions/complete/bulk", []H{complete(image)}).Expect(http.StatusCreated).Objects()
	if got := cms.Get("/questions/" + bulk[0].Str("uuid")).Expect(http.StatusOK).Object(); got.Str("image_uuid") != image {
		t.Fatalf("a question created in bulk has its image: %v", got)
	}
	updated := cms.Put(casePutPath, caseBody(image)).Expect(http.StatusOK).Object()
	if got := harness.Find(updated.List("questions"), "uuid", questionId); got.Str("image_uuid") != image {
		t.Fatalf("a question of a complete case has its image: %v", got)
	}

	cms.Post("/questions", question(theirs)).Expect(http.StatusUnprocessableEntity)
	cms.Put("/questions/"+questionId, question(theirs)).Expect(http.StatusUnprocessableEntity)
	cms.Post("/questions/complete", complete(theirs)).Expect(http.StatusUnprocessableEntity)
	cms.Put("/questions/"+extra+"/complete", complete(theirs)).Expect(http.StatusUnprocessableEntity)
	cms.Post("/questions/complete/bulk", []H{complete(theirs)}).Expect(http.StatusUnprocessableEntity)
	cms.Put(casePutPath, caseBody(theirs)).Expect(http.StatusUnprocessableEntity)

	reader := env.NewUser(t, training.Company, harness.WithPermissions(map[string]string{"QUESTIONS": "READ"}))
	if got := env.CMS(t, reader.Token).Get("/questions/" + questionId).Expect(http.StatusOK).Object(); got.Has("image") {
		t.Fatalf("a user without asset access gets no embedded image: %v", got)
	}

	courses := env.Courses(t, training.Trainee.Token)
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	current := func() harness.Object {
		return courses.Get(casePath(training) + "/questions/current").Expect(http.StatusOK).Object()
	}
	got := current().Obj("image")
	if got.Str("uuid") != image || got.Has("path") {
		t.Fatalf("the question has its image, without the object key: %v", got)
	}
	if status, _, _ := fetch(t, env, got.Str("url")); status != http.StatusOK {
		t.Fatalf("the trainee can load the question image from %q, got %d", got.Str("url"), status)
	}

	uploadAsset(t, cms, http.MethodPut, "/assets/"+image, training.Company.UUID, "", "new.png", "image/png", pngImage(t, color.Black)).Expect(http.StatusOK)
	if replaced := current().Obj("image").Str("url"); replaced == got.Str("url") {
		t.Fatalf("a replaced image has a new link, got %q again", replaced)
	}
	cms.Delete("/assets/" + image).Expect(http.StatusNoContent)
	if after := current(); after.Has("image") {
		t.Fatalf("a deleted image is gone from the question: %v", after)
	}
	if after := cms.Get("/questions/" + questionId).Expect(http.StatusOK).Object(); !after.IsNull("image_uuid") {
		t.Fatalf("a deleted image is cleared from the question: %v", after)
	}

	second := uploadAsset(t, cms, http.MethodPost, "/assets", training.Company.UUID, "", "second.png", "image/png", pngImage(t, color.White)).
		Expect(http.StatusCreated).Object().Str("uuid")
	cms.Put("/questions/"+training.Case.Questions["q2"], H{"case_uuid": training.Case.UUID, "type": "TRUE_FALSE", "option_sort_type": "INDEX", "image_uuid": second}).
		Expect(http.StatusOK)
	next := submit(t, courses, training, "q1", "right").Expect(http.StatusOK).Object().Obj("next_question")
	if next.Obj("image").Str("uuid") != second {
		t.Fatalf("the next question has its image: %v", next)
	}
}

func TestTermsAreSortedAlphabetically(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	terms := env.Courses(t, training.Trainee.Token).Get(casePath(training) + "/terms").Expect(http.StatusOK).Objects()
	if len(terms) != 2 || terms[0].Str("term") != "Alpha" || terms[1].Str("term") != "Zeta" {
		t.Fatalf("expected Alpha and Zeta, got %v", terms)
	}
	if got := env.Courses(t, env.NewTraining(t, false).Trainee.Token).Get(casePath(training) + "/terms").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("another company's terms must not be listed: %v", got)
	}
}

func TestConcurrentAnswersCountOnce(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)

	// Ten concurrent answers to the same question: one moves on, the rest are told the
	// question is no longer current.
	var wg sync.WaitGroup
	statuses := make([]int, 10)
	for i := range statuses {
		wg.Go(func() {
			statuses[i] = courses.Post(casePath(training)+"/questions/"+training.Case.Questions["q1"]+"/submit",
				H{"option_uuid": training.Case.Option("q1", "right")}).StatusCode
		})
	}
	wg.Wait()
	ok := 0
	for _, status := range statuses {
		switch status {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
		default:
			t.Fatalf("unexpected status %d in %v", status, statuses)
		}
	}
	if ok != 1 {
		t.Fatalf("exactly one answer counts, got %v", statuses)
	}
}

func TestCertificates(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, true)
	cms := env.CMS(t, training.Admin.Token)
	courses := env.Courses(t, training.Trainee.Token)
	second := harness.BuildCase(t, cms, training.Module, 1, harness.StandardCase())
	// Concept cases don't count.
	harness.BuildCase(t, cms, training.Module, 2, harness.CaseSpec{Status: "CONCEPT"})

	pass := func(built harness.BuiltCase) {
		run := harness.Training{Module: training.Module, Case: built}
		courses.Post(casePath(run)+"/start", nil).Expect(http.StatusOK)
		submit(t, courses, run, "q1", "right").Expect(http.StatusOK)
		submit(t, courses, run, "q2", "true").Expect(http.StatusOK)
	}

	pass(training.Case)
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("no certificate before every case is completed, got %v", got)
	}
	pass(second)

	certificates := courses.Get("/certificates").Expect(http.StatusOK).Objects()
	if len(certificates) != 1 || certificates[0].Str("module_uuid") != training.Module || certificates[0].Obj("module").Str("uuid") != training.Module {
		t.Fatalf("completing the module issues one certificate: %v", certificates)
	}
	id := certificates[0].Str("uuid")

	mail := env.Mail.WaitForOne(t, training.Trainee.Email, certificateSubject)
	if len(mail.Attachments) != 1 || mail.Attachments[0].FileName != "certificaat.pdf" {
		t.Fatalf("the email has the certificate attached: %+v", mail.Attachments)
	}
	if pdf := env.Mail.AttachmentData(t, mail, mail.Attachments[0]); !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatal("the attachment is a PDF")
	}

	harness.Eventually(t, 30*time.Second, "the certificate to be generated", func() error {
		res := courses.Get("/certificates/" + id + "/download")
		if res.StatusCode == http.StatusConflict {
			return errStillThere
		}
		res.Expect(http.StatusOK)
		if res.Header.Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(res.Body, []byte("%PDF-")) {
			t.Fatalf("expected a PDF, got %s", res.Header.Get("Content-Type"))
		}
		return nil
	})
	got := courses.Get("/certificates/" + id).Expect(http.StatusOK).Object()
	if got.IsNull("sent_at") || got.IsNull("asset_uuid") {
		t.Fatalf("a sent certificate has its PDF and sent_at: %v", got)
	}

	// Starting a completed case again is refused; resetting and passing it again keeps the one certificate.
	courses.Post("/modules/"+training.Module+"/cases/"+second.UUID+"/start", nil).Expect(http.StatusConflict)
	courses.Post("/modules/"+training.Module+"/cases/"+second.UUID+"/reset", nil).Expect(http.StatusOK)
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 1 || got[0].Str("uuid") != id {
		t.Fatalf("resetting a case keeps the certificate: %v", got)
	}
	pass(second)
	env.Mail.ExpectCount(t, training.Trainee.Email, certificateSubject, 1, 2*time.Second)
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 1 || got[0].Str("uuid") != id {
		t.Fatalf("passing a reset case again issues no second certificate: %v", got)
	}

	// Only the owner can see it.
	stranger := env.NewUser(t, training.Company, harness.InDepartments(training.Company.DepartmentUUID))
	env.Courses(t, stranger.Token).Get("/certificates/"+id).ExpectProblem(http.StatusNotFound, "certificate not found")
	env.Courses(t, stranger.Token).Get("/certificates/" + id + "/download").Expect(http.StatusNotFound)
	if got := env.Courses(t, stranger.Token).Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("a user only sees their own certificates, got %v", got)
	}
	courses.Get("/certificates/" + uuid.NewString()).Expect(http.StatusNotFound)
}

func TestCertificatesExpire(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, true)
	cms := env.CMS(t, training.Admin.Token)
	module := H{"department_uuid": training.Company.DepartmentUUID, "title": "Expiring", "certificate_enabled": true}
	setValidity := func(months any) *harness.Response {
		module["certificate_validity_months"] = months
		return cms.Put("/modules/"+training.Module, module)
	}
	pass := func(user *harness.User) H {
		courses := env.Courses(t, user.Token)
		courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
		submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
		submit(t, courses, training, "q2", "true").Expect(http.StatusOK)
		return certificateOf(t, env, user)
	}
	trainee := func() *harness.User {
		return env.NewUser(t, training.Company, harness.InDepartments(training.Company.DepartmentUUID))
	}

	for _, invalid := range []any{0, -1, 1201, 1.5, "12"} {
		setValidity(invalid).Expect(http.StatusUnprocessableEntity)
	}

	// Without a validity, certificates don't expire.
	unlimited := trainee()
	if certificate := pass(unlimited); !certificate.IsNull("expires_at") {
		t.Fatalf("expected no expiry date: %v", certificate)
	}

	if updated := setValidity(12).Expect(http.StatusOK).Object(); fmt.Sprint(updated["certificate_validity_months"]) != "12" {
		t.Fatalf("the module holds the validity: %v", updated)
	}
	first := trainee()
	certificate := pass(first)
	expectValidity(t, certificate, 12)
	mail := env.Mail.WaitForOne(t, first.Email, certificateSubject)
	if !strings.Contains(mail.Text, "Geldig tot") {
		t.Fatalf("the email says until when the certificate is valid:\n%s", mail.Text)
	}

	// Who changed the validity and which date a certificate got can be traced.
	issued := auditLog(t, cms, H{"resource": "module_certificates", "resource_id": certificate.Str("uuid"), "action": "CREATE"})
	if issued.Str("actor_uuid") != first.UUID || issued.Obj("changes").Obj("expires_at").Str("new") == "" {
		t.Fatalf("the entry holds who earned the certificate and when it expires: %v", issued)
	}
	expectChange(t, auditLogs(t, cms, H{"resource": "modules", "resource_id": training.Module, "action": "UPDATE"})[0], "certificate_validity_months", nil, float64(12))

	// A new validity only counts for new certificates, also those issued by the CMS.
	module["certificate_enabled"] = false
	setValidity(24).Expect(http.StatusOK)
	late := trainee()
	courses := env.Courses(t, late.Token)
	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	submit(t, courses, training, "q2", "true").Expect(http.StatusOK)
	module["certificate_enabled"], module["issue_existing_certificates"] = true, true
	setValidity(24).Expect(http.StatusOK)
	expectValidity(t, certificateOf(t, env, late), 24)
	if again := certificateOf(t, env, first); again.Str("expires_at") != certificate.Str("expires_at") {
		t.Fatalf("an issued certificate keeps its expiry date: %v, was %v", again, certificate)
	}
	if again := certificateOf(t, env, unlimited); !again.IsNull("expires_at") {
		t.Fatalf("an issued certificate doesn't start to expire: %v", again)
	}
}

// expireCertificates makes the certificates of a module expire yesterday, a month after
// they were earned.
func expireCertificates(t *testing.T, env *harness.Env, module string) {
	t.Helper()
	env.Exec(t, `UPDATE user_case_progress SET completed_at = completed_at - interval '1 month', started_at = started_at - interval '1 month'
		WHERE status = 'COMPLETED' AND case_uuid IN (SELECT uuid FROM cases WHERE module_uuid = $1)`, module)
	env.Exec(t, `UPDATE module_certificates SET issued_at = issued_at - interval '1 month', expires_at = now() AT TIME ZONE 'UTC' - interval '1 day'
		WHERE module_uuid = $1`, module)
}

func pass(t *testing.T, env *harness.Env, user *harness.User, module string, built harness.BuiltCase, action string) {
	t.Helper()
	run, courses := harness.Training{Module: module, Case: built}, env.Courses(t, user.Token)
	courses.Post(casePath(run)+"/"+action, nil).Expect(http.StatusOK)
	submit(t, courses, run, "q1", "right").Expect(http.StatusOK)
	submit(t, courses, run, "q2", "true").Expect(http.StatusOK)
}

func TestExpiredCertificatesMustBeEarnedAgain(t *testing.T) {
	env := harness.Get(t)
	if env.ComposeProject == "" || len(env.ComposeFiles) == 0 {
		t.Skip("set NTA_IT_COMPOSE_PROJECT and NTA_IT_COMPOSE_FILES (run.sh does) to restart queue-worker")
	}
	training := env.NewTraining(t, true)
	cms := env.CMS(t, training.Admin.Token)
	second := harness.BuildCase(t, cms, training.Module, 1, harness.StandardCase())
	courses := env.Courses(t, training.Trainee.Token)
	status := func(user *harness.User, built harness.BuiltCase) string {
		return env.Courses(t, user.Token).Get("/modules/" + training.Module + "/cases/" + built.UUID).Expect(http.StatusOK).Object().Obj("progress").Str("status")
	}
	cms.Put("/modules/"+training.Module, H{
		"department_uuid": training.Company.DepartmentUUID, "title": "Yearly", "certificate_enabled": true, "certificate_validity_months": 12,
	}).Expect(http.StatusOK)

	// Someone who left the department can't do the module again, so their progress stays.
	gone := env.NewUser(t, training.Company, harness.InDepartments(training.Company.DepartmentUUID))
	for _, user := range []*harness.User{training.Trainee, gone} {
		pass(t, env, user, training.Module, training.Case, "start")
		pass(t, env, user, training.Module, second, "start")
	}
	old := certificateOf(t, env, training.Trainee)
	env.Mail.WaitForOne(t, training.Trainee.Email, certificateSubject)
	cms.Delete("/user-departments/" + gone.UUID + "/" + training.Company.DepartmentUUID).Expect(http.StatusNoContent)

	// While the certificate is valid, nothing is reset.
	compose(t, env, "restart", "queue-worker")
	time.Sleep(3 * time.Second)
	if got := status(training.Trainee, second); got != "COMPLETED" {
		t.Fatalf("a valid certificate leaves the progress alone, got %s", got)
	}

	expireCertificates(t, env, training.Module)
	// The worker resets every minute, and when it starts.
	compose(t, env, "restart", "queue-worker")
	harness.Eventually(t, 30*time.Second, "the cases to be reset", func() error {
		for _, built := range []harness.BuiltCase{training.Case, second} {
			if got := status(training.Trainee, built); got != "NOT_STARTED" {
				return fmt.Errorf("the case is %s", got)
			}
		}
		return nil
	})
	if n := env.Count(t, "SELECT count(*) FROM user_case_progress WHERE user_uuid = $1 AND status = 'COMPLETED'", gone.UUID); n != 2 {
		t.Fatalf("someone who can't redo the module keeps their progress, got %d completed cases", n)
	}
	reset := auditLogs(t, cms, H{"resource": "user_case_progress", "resource_id": training.Trainee.UUID + "/" + second.UUID})[0]
	if reset.Str("service") != "queue-worker" || reset.Str("operation") != "ExpireCertificates" || !reset.IsNull("actor_uuid") {
		t.Fatalf("the reset can be traced to the expiry: %v", reset)
	}
	expectChange(t, reset, "status", "COMPLETED", "NOT_STARTED")

	// Every case has to be done again, not just one.
	pass(t, env, training.Trainee, training.Module, training.Case, "start")
	if got := certificateOf(t, env, training.Trainee); got.Str("uuid") != old.Str("uuid") || !got.IsNull("renewed_at") {
		t.Fatalf("no new certificate before every case is done again: %v", got)
	}
	pass(t, env, training.Trainee, training.Module, second, "start")

	certificates := courses.Get("/certificates").Expect(http.StatusOK).Objects()
	if len(certificates) != 2 || certificates[1].Str("uuid") != old.Str("uuid") || certificates[1].IsNull("renewed_at") || !certificates[0].IsNull("renewed_at") {
		t.Fatalf("the new certificate comes first and the expired one is kept: %v", certificates)
	}
	expectValidity(t, certificates[0], 12)
	env.Mail.ExpectCount(t, training.Trainee.Email, certificateSubject, 2, 3*time.Second)
	courses.Get("/certificates/" + old.Str("uuid") + "/download").Expect(http.StatusOK)

	// The new certificate protects the new progress.
	compose(t, env, "restart", "queue-worker")
	time.Sleep(3 * time.Second)
	if got := status(training.Trainee, second); got != "COMPLETED" {
		t.Fatalf("renewed progress stays completed, got %s", got)
	}
}

// Without certificates the worker leaves the module alone, so this shows that cms and
// courses themselves only count cases that were passed after the expiry date.
func TestExpiredCertificatesAreRenewedOnce(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, true)
	cms := env.CMS(t, training.Admin.Token)
	second := harness.BuildCase(t, cms, training.Module, 1, harness.StandardCase())
	module := func(enabled, issue bool) H {
		return H{"department_uuid": training.Company.DepartmentUUID, "title": "Renewed", "certificate_enabled": enabled,
			"certificate_validity_months": 1, "issue_existing_certificates": issue}
	}
	put := func(body H) *harness.Response { return cms.Put("/modules/"+training.Module, body) }

	put(module(true, false)).Expect(http.StatusOK)
	partly := env.NewUser(t, training.Company, harness.InDepartments(training.Company.DepartmentUUID))
	for _, user := range []*harness.User{training.Trainee, partly} {
		pass(t, env, user, training.Module, training.Case, "start")
		pass(t, env, user, training.Module, second, "start")
		certificateOf(t, env, user)
	}
	put(module(false, false)).Expect(http.StatusOK)
	expireCertificates(t, env, training.Module)

	pass(t, env, training.Trainee, training.Module, training.Case, "reset")
	pass(t, env, training.Trainee, training.Module, second, "reset")
	pass(t, env, partly, training.Module, second, "reset")

	var wg sync.WaitGroup
	statuses := make([]int, 5)
	for i := range statuses {
		wg.Go(func() { statuses[i] = put(module(true, true)).StatusCode })
	}
	wg.Wait()
	for _, status := range statuses {
		if status != http.StatusOK {
			t.Fatalf("unexpected statuses %v", statuses)
		}
	}
	if got := env.Courses(t, training.Trainee.Token).Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 2 {
		t.Fatalf("doing every case again renews the certificate once, got %v", got)
	}

	// Passing a case again isn't enough while the other one dates from before the expiry.
	pass(t, env, partly, training.Module, second, "reset")
	certificateOf(t, env, partly)
	pass(t, env, partly, training.Module, training.Case, "reset")
	if got := env.Courses(t, partly.Token).Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 2 {
		t.Fatalf("doing the last case again renews the certificate, got %v", got)
	}
}

func certificateOf(t *testing.T, env *harness.Env, user *harness.User) H {
	t.Helper()
	certificates := env.Courses(t, user.Token).Get("/certificates").Expect(http.StatusOK).Objects()
	if len(certificates) != 1 {
		t.Fatalf("expected one certificate, got %v", certificates)
	}
	return certificates[0]
}

func expectValidity(t *testing.T, certificate H, months int) {
	t.Helper()
	issued, err := time.Parse(time.RFC3339, certificate.Str("issued_at"))
	if err != nil {
		t.Fatal(err)
	}
	expires, err := time.Parse(time.RFC3339, certificate.Str("expires_at"))
	if err != nil {
		t.Fatal(err)
	}
	// The end of a month and daylight saving time can move it by a few days or an hour.
	if want := issued.AddDate(0, months, 0); expires.After(want.Add(2*time.Hour)) || expires.Before(want.AddDate(0, 0, -4)) {
		t.Fatalf("expected %d months after %s, got %s", months, issued, expires)
	}
}

func TestNoCertificateWhenDisabled(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	courses := env.Courses(t, training.Trainee.Token)

	courses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	submit(t, courses, training, "q1", "right").Expect(http.StatusOK)
	submit(t, courses, training, "q2", "true").Expect(http.StatusOK)

	env.Mail.ExpectCount(t, training.Trainee.Email, certificateSubject, 0, 3*time.Second)
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("no certificate for a module without certificates, got %v", got)
	}

	// Enabling certificates later only issues them when asked to.
	cms := env.CMS(t, training.Admin.Token)
	module := H{"department_uuid": training.Company.DepartmentUUID, "title": "Certified", "certificate_enabled": true}
	cms.Put("/modules/"+training.Module, module).Expect(http.StatusOK)
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 0 {
		t.Fatalf("enabling certificates doesn't issue them to past completions, got %v", got)
	}
	module["issue_existing_certificates"] = true
	cms.Put("/modules/"+training.Module, module).Expect(http.StatusOK)
	if got := courses.Get("/certificates").Expect(http.StatusOK).Objects(); len(got) != 1 {
		t.Fatalf("issue_existing_certificates issues certificates to past completions, got %v", got)
	}
	env.Mail.WaitForOne(t, training.Trainee.Email, certificateSubject)

	// Asking again doesn't issue a second one.
	cms.Put("/modules/"+training.Module, module).Expect(http.StatusOK)
	env.Mail.ExpectCount(t, training.Trainee.Email, certificateSubject, 1, 3*time.Second)
}

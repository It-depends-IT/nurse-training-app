package integration

import (
	"backend/integration/harness"
	"net/http"
	"strings"
	"testing"
	"time"
)

const reminderSubject = "Herinnering: uw training staat nog open"

// The stack looks for due reminders every second (COURSE_REMINDER_CHECK_INTERVAL),
// so a few seconds without an email means none is coming.
const noReminderWait = 4 * time.Second

func reminderSetting(companyId string, enabled bool) H {
	return H{
		"company_uuid":    companyId,
		"enabled":         enabled,
		"send_hour":       0,
		"inactivity_days": 3,
		"interval_days":   2,
		"max_reminders":   2,
	}
}

// backdate moves the company's users, memberships, modules and progress the given
// number of days into the past, as if that much time went by without anyone
// doing anything.
func backdate(t *testing.T, env *harness.Env, companyId string, days int) {
	t.Helper()
	users := "SELECT uuid FROM users WHERE company_uuid = $1"
	env.Exec(t, "UPDATE users SET created_at = created_at - make_interval(days => $2) WHERE company_uuid = $1", companyId, days)
	env.Exec(t, "UPDATE user_departments SET created_at = created_at - make_interval(days => $2) WHERE user_uuid IN ("+users+")", companyId, days)
	env.Exec(t, "UPDATE user_case_progress SET updated_at = updated_at - make_interval(days => $2) WHERE user_uuid IN ("+users+")", companyId, days)
	env.Exec(t, "UPDATE course_reminders SET created_at = created_at - make_interval(days => $2) WHERE user_uuid IN ("+users+")", companyId, days)
	env.Exec(t, "UPDATE modules SET created_at = created_at - make_interval(days => $2) "+
		"WHERE department_uuid IN (SELECT uuid FROM company_departments WHERE company_uuid = $1)", companyId, days)
}

func TestCourseReminderSettings(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	for label, change := range map[string]func(H){
		"hour above 23":       func(body H) { body["send_hour"] = 24 },
		"negative hour":       func(body H) { body["send_hour"] = -1 },
		"no inactivity":       func(body H) { body["inactivity_days"] = 0 },
		"no interval":         func(body H) { body["interval_days"] = 0 },
		"no reminders":        func(body H) { body["max_reminders"] = 0 },
		"over a year":         func(body H) { body["interval_days"] = 366 },
		"missing max":         func(body H) { delete(body, "max_reminders") },
		"missing enabled":     func(body H) { delete(body, "enabled") },
		"fractional interval": func(body H) { body["interval_days"] = 1.5 },
	} {
		t.Run(label, func(t *testing.T) {
			body := reminderSetting(company.UUID, true)
			change(body)
			cms.Post("/course-reminder-settings", body).Expect(http.StatusUnprocessableEntity)
		})
	}
	cms.Post("/course-reminder-settings", reminderSetting(other.UUID, true)).
		ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")

	setting := harness.Create(t, cms, "/course-reminder-settings", H{
		"company_uuid": company.UUID, "enabled": true, "send_hour": 9, "inactivity_days": 7, "interval_days": 5, "max_reminders": 3,
	})
	if !setting.Bool("enabled") || setting.Num("send_hour") != 9 || setting.Num("inactivity_days") != 7 ||
		setting.Num("interval_days") != 5 || setting.Num("max_reminders") != 3 || setting.Str("company_uuid") != company.UUID {
		t.Fatalf("the setting is stored as sent: %v", setting)
	}
	id := setting.Str("uuid")
	cms.Post("/course-reminder-settings", reminderSetting(company.UUID, false)).
		ExpectProblem(http.StatusConflict, "course reminder setting already exists")

	cms.Put("/course-reminder-settings/"+id, reminderSetting(other.UUID, true)).
		ExpectProblem(http.StatusUnprocessableEntity, "course reminder settings can't move to another company")
	updated := cms.Put("/course-reminder-settings/"+id, reminderSetting(company.UUID, false)).Expect(http.StatusOK).Object()
	if updated.Bool("enabled") || updated.Num("send_hour") != 0 || updated.Num("interval_days") != 2 {
		t.Fatalf("PUT replaces the setting: %v", updated)
	}
	if got := cms.Get("/course-reminder-settings/" + id).Expect(http.StatusOK).Object(); got.Bool("enabled") || got.Num("max_reminders") != 2 {
		t.Fatalf("a read after the update shows it at once: %v", got)
	}

	// Another company's setting doesn't exist for this admin.
	theirs := harness.Create(t, env.AdminCMS(t), "/course-reminder-settings", reminderSetting(other.UUID, false)).Str("uuid")
	cms.Get("/course-reminder-settings/"+theirs).ExpectProblem(http.StatusNotFound, "course reminder setting not found")
	cms.Put("/course-reminder-settings/"+theirs, reminderSetting(other.UUID, true)).Expect(http.StatusNotFound)
	cms.Delete("/course-reminder-settings/" + theirs).Expect(http.StatusNotFound)
	if got := cms.Get("/course-reminder-settings").Expect(http.StatusOK).Objects(); len(got) != 1 || got[0].Str("uuid") != id {
		t.Fatalf("only the own setting is listed: %v", got)
	}
	if env.AdminCMS(t).Get("/course-reminder-settings/" + theirs).Expect(http.StatusOK).Object().Bool("enabled") {
		t.Fatal("the other company's setting is left unchanged")
	}

	cms.Delete("/course-reminder-settings/" + id).Expect(http.StatusNoContent)
	cms.Get("/course-reminder-settings/"+id).ExpectProblem(http.StatusNotFound, "course reminder setting not found")
	// A new one can be made after deleting.
	harness.Create(t, cms, "/course-reminder-settings", reminderSetting(company.UUID, true))
}

func TestCourseRemindersRemindIdleTrainees(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	company := training.Company
	cms := env.CMS(t, training.Admin.Token)
	title := cms.Get("/modules/" + training.Module).Expect(http.StatusOK).Object().Str("title")
	idle := training.Trainee

	finished := env.NewUser(t, company, harness.InDepartments(company.DepartmentUUID))
	finishedCourses := env.Courses(t, finished.Token)
	finishedCourses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	submit(t, finishedCourses, training, "q1", "right").Expect(http.StatusOK)
	submit(t, finishedCourses, training, "q2", "true").Expect(http.StatusOK)
	inactive := env.NewUser(t, company, harness.InDepartments(company.DepartmentUUID), harness.WithStatus("INACTIVE"), harness.WithoutLogin())
	noModules := env.NewUser(t, company)
	backdate(t, env, company.UUID, 10)

	// Made progress today, or got the module today.
	active := env.NewUser(t, company, harness.InDepartments(company.DepartmentUUID))
	env.Courses(t, active.Token).Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	newcomer := env.NewUser(t, company, harness.InDepartments(company.DepartmentUUID))

	// Nothing happens before the company enables reminders.
	setting := harness.Create(t, cms, "/course-reminder-settings", reminderSetting(company.UUID, false)).Str("uuid")
	env.Mail.ExpectCount(t, idle.Email, reminderSubject, 0, noReminderWait)

	cms.Put("/course-reminder-settings/"+setting, reminderSetting(company.UUID, true)).Expect(http.StatusOK)
	email := env.Mail.WaitForOne(t, idle.Email, reminderSubject)
	for _, want := range []string{"Beste Trainee,", "- " + title + ": 0 van 1 casus afgerond", "https://localhost"} {
		if !strings.Contains(email.Text, want) {
			t.Fatalf("the reminder contains %q:\n%s", want, email.Text)
		}
	}
	if count := env.Count(t, "SELECT COUNT(*) FROM course_reminders WHERE user_uuid = $1 AND sent_at IS NOT NULL", idle.UUID); count != 1 {
		t.Fatalf("the reminder is recorded as sent, got %d", count)
	}

	// Only the idle trainee with an unfinished module is reminded, and only once a day.
	env.Mail.ExpectCount(t, idle.Email, reminderSubject, 1, noReminderWait)
	for _, user := range []*harness.User{finished, inactive, noModules, active, newcomer, training.Admin} {
		if got := env.Mail.Count(t, user.Email, reminderSubject); got != 0 {
			t.Fatalf("%s got %d reminders", user.Email, got)
		}
	}

	// The next one follows after interval_days, until max_reminders.
	backdate(t, env, company.UUID, 2)
	env.Mail.WaitFor(t, idle.Email, reminderSubject, 2, 30*time.Second)
	backdate(t, env, company.UUID, 2)
	env.Mail.ExpectCount(t, idle.Email, reminderSubject, 2, noReminderWait)

	// Progress starts the count again, once the trainee is idle again.
	idleCourses := env.Courses(t, idle.Token)
	idleCourses.Post(casePath(training)+"/start", nil).Expect(http.StatusOK)
	env.Mail.ExpectCount(t, idle.Email, reminderSubject, 2, noReminderWait)
	env.Exec(t, "UPDATE course_reminders SET created_at = created_at - interval '10 days' WHERE user_uuid = $1", idle.UUID)
	env.Exec(t, "UPDATE user_case_progress SET updated_at = updated_at - interval '5 days' WHERE user_uuid = $1", idle.UUID)
	env.Mail.WaitFor(t, idle.Email, reminderSubject, 3, 30*time.Second)

	// A change of the settings applies at once: disabled, nothing is sent anymore.
	cms.Put("/course-reminder-settings/"+setting, reminderSetting(company.UUID, false)).Expect(http.StatusOK)
	backdate(t, env, company.UUID, 10)
	env.Mail.ExpectCount(t, idle.Email, reminderSubject, 3, noReminderWait)
}

func TestCourseRemindersWaitForTheSendHour(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	amsterdam, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		t.Fatal(err)
	}
	if time.Now().In(amsterdam).Hour() == 23 {
		t.Skip("there is no later hour today")
	}
	training := env.NewTraining(t, false)
	backdate(t, env, training.Company.UUID, 10)

	setting := reminderSetting(training.Company.UUID, true)
	setting["send_hour"] = 23
	harness.Create(t, env.CMS(t, training.Admin.Token), "/course-reminder-settings", setting)
	env.Mail.ExpectCount(t, training.Trainee.Email, reminderSubject, 0, noReminderWait)
}

func TestCourseRemindersThatAreNoLongerNeededAreCancelled(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	training := env.NewTraining(t, false)
	cms := env.CMS(t, training.Admin.Token)

	// A reminder that was queued before the company turned reminders off, and one
	// for a trainee who finished everything since.
	harness.Create(t, cms, "/course-reminder-settings", reminderSetting(training.Company.UUID, false))
	var disabledId string
	env.QueryRow(t, "INSERT INTO course_reminders (user_uuid) VALUES ($1) RETURNING uuid", []any{training.Trainee.UUID}, &disabledId)
	env.Publish(t, "course-reminders", []byte(`{"course_reminder_uuid":"`+disabledId+`"}`))

	other := env.NewTraining(t, false)
	harness.Create(t, env.CMS(t, other.Admin.Token), "/course-reminder-settings", reminderSetting(other.Company.UUID, true))
	courses := env.Courses(t, other.Trainee.Token)
	courses.Post(casePath(other)+"/start", nil).Expect(http.StatusOK)
	submit(t, courses, other, "q1", "right").Expect(http.StatusOK)
	submit(t, courses, other, "q2", "true").Expect(http.StatusOK)
	var finishedId string
	env.QueryRow(t, "INSERT INTO course_reminders (user_uuid) VALUES ($1) RETURNING uuid", []any{other.Trainee.UUID}, &finishedId)
	env.Publish(t, "course-reminders", []byte(`{"course_reminder_uuid":"`+finishedId+`"}`))

	// They are deleted, so they don't count towards the interval and the maximum.
	for _, id := range []string{disabledId, finishedId} {
		harness.Eventually(t, 30*time.Second, "the reminder to be cancelled", func() error {
			if env.Count(t, "SELECT COUNT(*) FROM course_reminders WHERE uuid = $1", id) != 0 {
				return errStillThere
			}
			return nil
		})
	}
	for _, user := range []*harness.User{training.Trainee, other.Trainee} {
		env.Mail.ExpectCount(t, user.Email, reminderSubject, 0, 0)
	}
	if env.HasMessage(t, "course-reminders.dead", []byte(`{"course_reminder_uuid":"`+disabledId+`"}`)) {
		t.Fatal("a cancelled reminder is dropped, not dead-lettered")
	}
}

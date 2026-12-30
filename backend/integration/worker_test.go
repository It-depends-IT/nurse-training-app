package integration

import (
	"backend/integration/harness"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The worker tests don't run in parallel: they inspect the dead-letter queues, which
// they share.

var workerQueues = map[string]string{
	"certificates":        "certificate_uuid",
	"password-resets":     "password_reset_uuid",
	"email-verifications": "email_verification_uuid",
	"course-reminders":    "course_reminder_uuid",
}

func TestWorkerDeadLettersMalformedMessages(t *testing.T) {
	env := harness.Get(t)

	for queue, field := range workerQueues {
		t.Run(queue, func(t *testing.T) {
			marker := harness.Unique("malformed")
			for _, body := range []string{
				`not json ` + marker,
				`{"` + field + `":"` + uuid.Nil.String() + `","marker":"` + marker + `"}`,
				`{"` + field + `":"not-a-uuid","marker":"` + marker + `"}`,
				`{"marker":"` + marker + `"}`,
			} {
				env.Publish(t, queue, []byte(body))
				env.TakeDeadLetter(t, queue+".dead", []byte(body), 30*time.Second)
			}
		})
	}
}

func TestWorkerDropsMessagesForUnknownRows(t *testing.T) {
	env := harness.Get(t)

	for queue, field := range workerQueues {
		t.Run(queue, func(t *testing.T) {
			body := []byte(`{"` + field + `":"` + uuid.NewString() + `","user_uuid":"` + uuid.NewString() + `","module_uuid":"` + uuid.NewString() + `"}`)
			env.Publish(t, queue, body)
			harness.Eventually(t, 30*time.Second, "the message to be consumed", func() error {
				if env.QueueDepth(t, queue) != 0 {
					return errStillThere
				}
				return nil
			})
			// A row that doesn't exist will never exist: retrying is pointless and it
			// isn't an error worth keeping.
			time.Sleep(2 * time.Second)
			if env.HasMessage(t, queue+".dead", body) {
				t.Fatal("a message for a row that doesn't exist is dropped, not dead-lettered")
			}
		})
	}
}

func TestWorkerSendsEachEmailOnce(t *testing.T) {
	env := harness.Get(t)
	company := env.NewCompany(t)
	user := env.NewUser(t, company, harness.WithoutLogin())

	forgotPassword(t, env, user.Email, "")
	first := env.Mail.WaitForOne(t, user.Email, resetSubject).Token(t)
	var resetId string
	env.QueryRow(t, "SELECT uuid FROM password_resets WHERE user_uuid = $1", []any{user.UUID}, &resetId)

	// A duplicate message, like after a redelivery or from the reconciler, sends nothing.
	body := []byte(`{"password_reset_uuid":"` + resetId + `"}`)
	env.Publish(t, "password-resets", body)
	env.Mail.ExpectCount(t, user.Email, resetSubject, 1, 3*time.Second)
	submitReset(t, env, first, "still-the-first-token", "still-the-first-token").Expect(http.StatusNoContent)

	// So does a message for a reset that expired before it was sent.
	var expiredId string
	env.QueryRow(t, "INSERT INTO password_resets (user_uuid, expires_at) VALUES ($1, now() - interval '1 second') RETURNING uuid",
		[]any{user.UUID}, &expiredId)
	expired := []byte(`{"password_reset_uuid":"` + expiredId + `"}`)
	env.Publish(t, "password-resets", expired)
	env.Mail.ExpectCount(t, user.Email, resetSubject, 1, 3*time.Second)
	if env.HasMessage(t, "password-resets.dead", expired) {
		t.Fatal("an expired reset is dropped, not dead-lettered")
	}
}

func TestWorkerDeadLettersUndeliverableEmail(t *testing.T) {
	env := harness.Get(t)
	company := env.NewCompany(t)

	// An address the CMS would never accept, so the mail server can't be asked to
	// deliver to it.
	var userId, resetId string
	env.QueryRow(t, "INSERT INTO users (email, status, company_uuid, email_verified_at) VALUES ($1, 'ACTIVE', $2, now()) RETURNING uuid",
		[]any{"not an address <" + harness.Unique("x") + ">>@@", company.UUID}, &userId)
	env.QueryRow(t, "INSERT INTO password_resets (user_uuid, expires_at) VALUES ($1, now() + interval '1 hour') RETURNING uuid",
		[]any{userId}, &resetId)

	body := []byte(`{"password_reset_uuid":"` + resetId + `"}`)
	env.Publish(t, "password-resets", body)
	// A permanent failure is dead-lettered at once, not retried five times.
	env.TakeDeadLetter(t, "password-resets.dead", body, 15*time.Second)
}

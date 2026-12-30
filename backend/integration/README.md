# Integration tests

Black-box tests of the whole backend: the production images of every service run with
docker compose, and the tests talk to them over HTTP, like the frontend does. They also
read Mailpit for emails, RabbitMQ for dead letters and Postgres to check what was stored.

```sh
backend/integration/run.sh                    # build and start the stack, run everything, remove the stack
backend/integration/run.sh -run 'TestPasskey' # extra arguments go to `go test`
NTA_IT_KEEP=1 backend/integration/run.sh      # leave the stack running afterwards...
NTA_IT_REUSE=1 backend/integration/run.sh -run TestCourse   # ...and run tests against it again
NTA_IT_IMAGE_TAG=<tag> backend/integration/run.sh  # don't build: use the loaded nta-integration-<service>:<tag> images
```

`run.sh` starts a separate compose project (`nta-integration`) with its own ports and
volumes, so it runs next to the development stack and never touches its data. It ignores
your `.env`: the settings the tests depend on are pinned in `compose.override.yml`. The
stack needs internet access, because Turnstile tokens are checked by Cloudflare, with
Cloudflare's test keys.

The backend images are called `nta-integration-<service>:local`. In a pull request, the
`integration-tests` job doesn't build them: it loads the images `build-images` built for
the commit as `nta-integration-<service>:<sha>` and runs `run.sh` with
`NTA_IT_IMAGE_TAG=<sha>`, so the images that are tested are the ones that are scanned.
With `NTA_IT_IMAGE_TAG` set, a missing image fails the run instead of being built.

On a failure, the last 200 log lines of every service are written to
`$TMPDIR/nta-integration.log`. A whole run takes about 4 minutes, most of it the
reconciler test that waits for queued emails.

## The stack

`compose.override.yml` on top of `docker-compose.yml`:

| Service                  | Port                 | Why                                                                     |
| ------------------------ | -------------------- | ----------------------------------------------------------------------- |
| auth, cms, courses, docs | 18001-18003, 18000   | Production images, `SEED_DATABASE=true`                                 |
| auth-turnstile-reject    | 18004                | auth with Cloudflare's always-failing Turnstile key                     |
| auth-turnstile-offline   | 18005                | auth that can't reach Cloudflare, to test that Turnstile fails closed   |
| metrics                  | 19461-19464          | auth, cms, courses, queue-worker                                        |
| postgres                 | 15432                | Fixtures that the API doesn't offer: password hashes, backdated rows    |
| rabbitmq                 | 15673                | Publishing malformed messages and reading dead-letter queues            |
| mailpit                  | 18025                | Reading the emails                                                      |
| rustfs                   | 19000                | The CDN that serves logos                                               |
| valkey                   | 16380                |                                                                         |

HAProxy is left out. To run the tests against another stack, set the `NTA_IT_*` URLs in
`harness/env.go`.

## Layout

- `harness/` holds the plumbing: the HTTP client with problem+json assertions (`http.go`),
  fixtures that create companies, users, roles and complete cases (`fixtures.go`), Mailpit
  (`mailpit.go`), RabbitMQ (`rabbitmq.go`), JWT forging (`tokens.go`) and a software
  WebAuthn authenticator for passkeys (`webauthn.go`).
- One file per area: `auth_*`, `cms_*`, `courses_test.go`, `worker_test.go`,
  `platform_test.go` (health, OpenAPI, docs, metrics, response cache) and
  `resilience_test.go`.

## Writing tests

- Test against the documented behaviour (`docs/`, operation descriptions), not against
  what the code happens to do. A test that fails because the code is wrong stays red.
- Every test creates its own company with `env.NewCompany(t)` and calls `t.Parallel()`,
  so tests don't see each other's data. Don't change the seed data.
- Tests that need the stack to themselves (`worker_test.go`, `resilience_test.go`,
  `TestResponseCache`)
  don't call `t.Parallel()`: Go runs them before the parallel tests resume.
- Prefer the API for setup. Go to the database only for what the API can't do, such as
  setting a password without the email flow or making a token expire.
- Check the status, and for errors the `detail`: `res.ExpectProblem(422, "...")`.
- Wait for asynchronous work with `harness.Eventually` or `env.Mail.WaitFor`, never with
  a fixed sleep, except to prove that something does *not* happen.

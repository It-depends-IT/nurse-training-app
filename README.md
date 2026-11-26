# Nurse Training App

## Development setup

Enable the repository's git hooks once per clone:

```sh
git config core.hooksPath .hooks
```

The pre-commit hook checks that every backend Go module is tidy. Each service's
Docker image is built without `go.work`, so each module's `go.mod`/`go.sum`
must list all of its own dependencies. After adding or changing imports, run
`go mod tidy` in the affected module (it ignores `go.work`, so plain `go mod tidy`
is enough).

## Local services

`docker compose up` also starts the infrastructure for background jobs:

| Service  | URL                    | Purpose                                                          |
|----------|------------------------|------------------------------------------------------------------|
| RabbitMQ | http://localhost:15672 | Message queue management UI (`nurse` / `nurse`)                  |
| RustFS   | http://localhost:9001  | S3-compatible storage console (`nurse-dev` / `nurse-dev-secret`) |
| Mailpit  | http://localhost:8025  | Catches every email sent by `queue-worker`                       |

Set `SEED_DATABASE=true` to get a demo module with certificates enabled: log in as
`nurse@demo-hospital.test` (`password123`), finish the "Unresponsive patient" case and
the certificate shows up in Mailpit and under `GET /api/courses/certificates`.

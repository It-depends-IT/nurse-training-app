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
| Valkey   | redis://localhost:6380 | Shared response, session and permission cache (password `nurse`) |

Every GET response of auth (`/me`, passkeys, roles), cms and courses is cached in
Valkey per user, and so are checked sessions and permissions. Cached data is never
updated: writes bump the version of the data they change, and stale entries are
skipped (`backend/shared/cache`). A change to one user (their profile, departments,
password, progress) bumps only `user:<id>`, which their session, permissions and
responses depend on; the shared namespaces (`org`, `users`, `accounts`, `content`,
`progress`, `activity`) are for data many users see. Sessions and permissions also
depend on `accounts` (role definitions, company and user deletes), never on `users`. Responses carry `X-Cache: HIT`, `MISS` or `BYPASS`
(Valkey is off, down or slow, so the response came from the database and was not stored). Writes
that bypass the services must bump the versions themselves: `db-manager` does after
migrating and seeding; for anything else, run `valkey-cli -p 6380 -a nurse FLUSHALL`.

## Metrics

auth, cms, courses and queue-worker serve Prometheus metrics on a port of their own,
`METRICS_PORT` (default 9464), at `/metrics`. It is separate from `PORT` so HAProxy never
exposes it. In compose it isn't mapped to the host: `docker compose exec auth wget -qO- 127.0.0.1:9464/metrics`.
The Grafana dashboard for them is in the deployment repo (`monitoring/grafana/dashboards/nurse-training-app.json`).

| Metric | Labels | What it counts |
|--------|--------|----------------|
| `nta_cache_lookups_total` | `kind`, `result` | Cache lookups: `hit`, `miss`, `stale` (namespace invalidated since) or `bypass`. `kind` is the key prefix: `session`, `permissions`, `branding`, `response` |
| `nta_cache_bypasses_total` | `kind`, `reason` | Lookups that went to the database without the cache: `disabled`, `unavailable` (circuit open), `timeout`, `error`, `canceled`, `recovering` (Valkey back after a missed invalidation), `anonymous` (no session) |
| `nta_cache_loads_total` | `kind`, `result` | Loads from the database after a miss: `loaded`, `error`, or `shared` (waited on another request's load) |
| `nta_cache_load_duration_seconds` | `kind` | How long those loads take |
| `nta_cache_writes_total` | `kind`, `result` | `stored`, `error`, `unavailable`, or `skipped` (the lookup was bypassed, so there's no version stamp) |
| `nta_cache_invalidations_total` | `cache_namespace`, `result` | Namespace version bumps (`user:<id>` counted as `user`) |
| `nta_cache_deletes_total`, `nta_cache_full_invalidations_total`, `nta_cache_enabled` | | Direct deletes, invalidate-everything after an outage, whether `VALKEY_URL` is set |
| `nta_response_cache_requests_total` | `operation`, `result` | Per cached GET operation: `hit`, `miss`, `stale`, `bypass` |
| `nta_response_cache_not_stored_total` | `operation`, `reason` | Misses that weren't stored: `status` (not 200) or `too_large` (over 1 MiB) |
| `nta_http_requests_total`, `nta_http_request_duration_seconds`, `nta_http_requests_in_flight` | `method`, `route`, `status` | HTTP traffic by route template |
| `nta_circuit_breaker_state`, `nta_circuit_breaker_transitions_total` | `dependency` | 0 closed, 1 half-open, 2 open |
| `nta_dependency_calls_total`, `nta_dependency_call_duration_seconds` | `dependency`, `result` | Calls through a resilience guard: `ok`, `error`, `timeout`, `canceled`, `rejected` |
| `nta_database_replica_up`, `go_sql_*` | `db_name` | Whether reads go to the replica; connection pool stats of `primary` and `replica` |

Plus the standard `go_*` and `process_*` metrics. Every label value comes from a fixed set in the
code, never from user input. Counters are created at 0 on startup, so the first bypass of an
outage shows up in `rate()` and `increase()`.

## Audit logs

Every change to the data, login, failed login and refused request is recorded in `audit_logs`: who, when,
from where, and the old and new values. Read them with `GET /api/cms/audit-logs` (permission `AUDIT_LOGS`).
The database rejects changing or deleting entries. Set `AUDIT_LOG_RETENTION_MONTHS` (whole months, at least 1)
on `queue-worker` to prune older entries; by default they are kept forever.
See [ADR-014](docs/ADR/ADR-014.md).

## Integration tests

`backend/integration/run.sh` builds the production images (in a pull request, CI tests the
images the pipeline built instead), starts the whole stack in a separate compose project and runs black-box tests against every service. It runs next to
the development stack without touching its data, and needs internet access for Turnstile.
See [backend/integration/README.md](backend/integration/README.md).

## Demo data

Set `SEED_DATABASE=true` to get a demo module with certificates enabled: log in as
`nurse@demo-hospital.test` (`password123`), finish the "Unresponsive patient" case and
the certificate shows up in Mailpit and under `GET /api/courses/certificates`.

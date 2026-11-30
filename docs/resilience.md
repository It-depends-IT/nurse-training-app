# Resilience: failure point assessment

This document lists every place where a failing or slow dependency could break the application, what happened before, and how it is handled now. The design decision behind it is [ADR-009](./ADR/ADR-009.md).

## Dependencies

```mermaid
flowchart LR
    client([Client]) --> haproxy[HAProxy]
    haproxy --> auth & cms & courses & docs
    auth & cms & courses --> postgres[(Postgres)]
    cms & courses -->|publish| rabbitmq[[RabbitMQ]]
    courses -->|download PDF| s3[(S3)]
    rabbitmq -->|consume| worker[queue-worker]
    worker --> postgres
    worker -->|re-queue| rabbitmq
    worker --> s3
    worker --> smtp[SMTP]
```

Postgres is the only dependency the API services cannot work without. Everything else should degrade one feature, not the service.

## Failure points

| #   | Failure point                                                                                                                                                                                         | Impact before                                                                                                                                                                           | Fix                                                                                                                                                                                                                                         |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| F1  | **Dual write.** A certificate is committed to Postgres, then published to RabbitMQ. The publish can fail (broker down, service restarted in between).                                                  | The certificate was never emailed. A retry did not help: the insert hits `ON CONFLICT DO NOTHING`, so `created` is false and nothing is published again.                                  | `module_certificates.queued_at` is set once the broker confirmed the message. A **reconciler** in `queue-worker` re-queues certificates that are unsent and were never queued (after a 2 minute grace period) or were queued over an hour ago. |
| F2  | **Retries exhausted during an outage.** The worker requeued a failed message after 10s; after 5 deliveries it was dead-lettered.                                                                       | A one-minute SMTP or S3 outage moved every pending certificate to `certificates.dead` for good.                                                                                         | Each dependency has a **circuit breaker**. While one is open, the consumer **holds** the message (up to 10 minutes, below RabbitMQ's `consumer_timeout`) instead of failing it, so outages don't use up deliveries. The reconciler (F1) re-queues anything that was dead-lettered anyway. |
| F3  | **Publishing blocks requests.** `amqp.Dial` takes no context (up to 30s) and ran under a mutex.                                                                                                        | With the broker down, every request completing a module waited for a dial, one after another.                                                                                          | Context-aware dial and lock; per-attempt timeout (2s), 2 quick retries, then a breaker that fails publishes in milliseconds. Total publish time is capped at 5s.                                                                             |
| F4  | **Startup ordering.** The database was pinged once at startup.                                                                                                                                        | If Postgres was not ready (OpenShift has no `depends_on`), the service exited and crash-looped.                                                                                         | `database.Connect` retries with exponential backoff and jitter for up to 2 minutes.                                                                                                                                                         |
| F5  | **No query timeouts.** Repositories don't pass a context to GORM.                                                                                                                                     | A slow query or a held lock kept a pool connection forever; 10 of them froze the service.                                                                                               | Postgres enforces `statement_timeout` (15s), `lock_timeout` (5s) and `idle_in_transaction_session_timeout` (60s) per session, plus a 5s connect timeout. Migrations keep statements unbounded but wait at most 1 minute for a lock.             |
| F6  | **No HTTP server timeouts or graceful shutdown.** `gin.Run` uses a bare `http.Server`.                                                                                                                 | Slow clients could hold connections indefinitely (slowloris), and every deploy dropped in-flight requests.                                                                              | `httpserver.Run` sets read/header/write/idle timeouts and drains in-flight requests for up to 20s on `SIGTERM`. Every request context gets a 30s deadline.                                                                                  |
| F7  | **One health endpoint that includes the database.**                                                                                                                                                   | Used as a liveness probe, a short database outage would restart every instance at once, which fixes nothing.                                                                            | `/livez` (process alive, use for liveness) and `/healthz` (database reachable, use for readiness and HAProxy).                                                                                                                              |
| F8  | **S3 and SMTP calls without deadlines or breakers.** The worker passed its root context.                                                                                                               | A hung dependency stalled the worker; a dead one was retried on every message.                                                                                                          | `resilience.Guard` around S3 (20s timeout, breaker) and SMTP (45s timeout, 2 retries with backoff, breaker). A download while S3 is unavailable answers `503` instead of `500`.                                                            |
| F9  | **All mail errors treated alike.**                                                                                                                                                                    | A rejected recipient (SMTP 5xx) was retried 5 times like a network error.                                                                                                               | 5xx replies and invalid addresses are `mailer.ErrPermanent`: dead-lettered at once and they don't count against the SMTP breaker.                                                                                                          |
| F10 | **Sent but not recorded.** The email was sent, then `MarkCertificateSent` failed.                                                                                                                      | The message was requeued and the email sent twice.                                                                                                                                      | Worker database calls retry with backoff (3 retries) to ride out a short blip.                                                                                                                                                              |
| F11 | **A panic in a message handler.**                                                                                                                                                                     | Crashed the worker process.                                                                                                                                                             | The consumer recovers, logs the stack and requeues the message; the delivery limit dead-letters it if it keeps panicking.                                                                                                                  |
| F12 | **Fixed reconnect delay.**                                                                                                                                                                            | All workers reconnected every 5s in lockstep after a broker restart.                                                                                                                    | Exponential backoff with jitter (0.5s up to 15s).                                                                                                                                                                                          |
| F13 | **HAProxy: TCP checks only, no retries, no limits.**                                                                                                                                                  | Traffic was routed to instances that could not reach the database; overload was passed straight through.                                                                               | HTTP checks on `/healthz`; retry on connection failure only (safe for POST); `maxconn 100` per server with a 5s queue, after which HAProxy sheds load with `503`.                                                                          |

## Policies

All policies are built from [failsafe-go](https://failsafe-go.dev/) in `backend/shared/resilience`. A `Guard` composes, outermost first: retry → circuit breaker → timeout per attempt.

| Dependency                | Timeout / attempt | Retries               | Breaker opens after  | Open for | Not counted as failure       |
| ------------------------- | ----------------- | --------------------- | -------------------- | -------- | ---------------------------- |
| RabbitMQ publish          | 2s                | 2 (100–500ms backoff) | 3 failures in a row  | 15s      | broker nack                  |
| S3                        | 20s               | AWS SDK's own         | 5 failures in a row  | 30s      | `storage.ErrNotFound`        |
| SMTP                      | 45s               | 2 (2–10s backoff)     | 3 failures in a row  | 1m       | `mailer.ErrPermanent`        |
| Postgres (worker)         | 15s               | 3 (0.5–5s backoff)    | 5 failures in a row  | 15s      | `gorm.ErrRecordNotFound`     |
| Startup (Postgres)        | 5s                | until 2m              | –                    | –        | –                            |
| Startup / reconnect (AMQP) | 5s               | until 10m, then again | –                    | –        | –                            |

A caller cancelling its own context never opens a breaker. After the open period, a single trial call decides whether the breaker closes or opens again.

## Verification

Each scenario was run against a throwaway `docker compose` stack:

| Scenario                                                       | Result                                                                                                                                                   |
| -------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| F1/F3: RabbitMQ stopped, 4 users complete a module             | First request capped at 5.0s (was 7.8s with only a dial timeout), then the breaker opened and the next requests took ~20ms. All 4 certificates were emailed by the reconciler after RabbitMQ was back. |
| F2: SMTP stopped for 2.5 minutes, 1 certificate issued          | Message held unacknowledged, nothing dead-lettered; sent within seconds of SMTP returning.                                                              |
| F4: `courses` restarted while Postgres was down                | Retried with backoff for about 45s, then started by itself.                                                                                              |
| F5: `SELECT pg_sleep(16)`                                       | Cancelled after 15s by `statement_timeout`.                                                                                                              |
| F6: `SIGTERM`                                                   | Drained and exited with code 0.                                                                                                                          |
| F7/F13: Postgres stopped                                        | `/livez` 200, `/healthz` 503; HAProxy marked the services down and answered `503` in 6ms.                                                                |

Policy semantics are covered by unit tests in `backend/shared/resilience`.

## Known gaps

- **Duplicate emails across worker replicas.** The worker checks `sent_at` before sending, but two replicas handling a duplicate message at the same moment could both send. This needs a claim on the certificate (like the reconciler's) before sending; with a single worker it cannot happen.
- **Request cancellation.** Repositories don't use the request context, so a query keeps running after the client gave up, until `statement_timeout`. Passing `ctx` through every repository would fix this and is worth doing when they are touched.
- **Auth depends on Postgres on every request** (revocation list, user, permissions). A database outage therefore makes every API unavailable. Caching permissions for a short time would soften this, at the cost of revocations taking effect later.
- **No worker health check.** `queue-worker` has no HTTP server, so a stuck consumer is only visible in the logs.
- **Graceful shutdown on OpenShift.** Kubernetes removes a pod from the endpoints in parallel with sending `SIGTERM`; add a short `preStop` sleep in the deployment so no new requests arrive after the drain starts.
- **Permanently failing certificates** (e.g. a mailbox that rejects them) are re-queued hourly for 7 days. There is no "failed" status to stop this sooner or to show it to an admin.

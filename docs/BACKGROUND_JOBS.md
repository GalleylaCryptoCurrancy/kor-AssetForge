# Background Jobs

Slow work runs outside the HTTP request, in a Redis-backed job queue built on
[asynq](https://github.com/hibiken/asynq). The API enqueues a job and returns
right away. A worker picks the job up, runs it, and retries it with backoff if
it fails.

## Components

| Piece | Location |
|---|---|
| Worker, retry policy, metrics middleware | `backend/jobs/worker.go` |
| Task types, payloads, handlers | `backend/jobs/tasks/tasks.go` |
| AML screening logic (shared with the sync endpoint) | `backend/services/compliance/async.go` |
| Admin status API | `backend/handlers/jobs.go` |
| Wiring | `startJobWorker` in `backend/main.go` |
| Alerts | `monitoring/alerts/background_jobs.yml` |

The worker uses the same Redis client as the cache (`REDIS_URL`). If Redis is
unavailable at startup, jobs are disabled and the work runs inline as before,
so local development without Redis still works.

## Jobs

| Type | Queue | Max retries | Triggered by |
|---|---|---|---|
| `compliance:aml_screen` | `critical` | 5 | `POST /api/v1/kyc/submit` |
| `email:deliver` | `default` | 8 | every `EmailService` send (verification, KYC updates, transaction confirmations, reports, ...) |

Queue weights are `critical: 6` and `default: 3`, so compliance work is
picked first without starving email.

### AML screening on KYC submission

`POST /kyc/submit` stores the record and enqueues `compliance:aml_screen`. The
response now returns `"aml_screening_status": "pending"` instead of the final
result. Clients should poll `GET /kyc/status` or rely on the status email.
If enqueueing fails, the handler screens inline and returns the result as
before. The manual `POST /kyc/aml/screen` endpoint is still synchronous.

The job keeps the existing compliance rules. A provider error or a `flagged`
result moves the record to `review` and writes a compliance audit entry. A
provider error is also returned, so the job is retried. A record that no
longer exists is not retried.

### Email delivery

`EmailService` renders the message as before and then enqueues
`email:deliver` with the rendered message. The job calls `SendWithFailover`,
which tries each configured provider. If every provider fails, the job is
retried. Queued mail survives restarts, which the old in-process channel did
not. If enqueueing fails, the message falls back to the in-process channel.

## Retries and failures

Retry delay is exponential: 10s, 20s, 40s, 80s ... capped at 30 minutes
(`jobs.RetryDelay`). Returning an error wrapping `asynq.SkipRetry` archives
the job immediately. Use it for errors that will never succeed, such as a bad
payload or a missing record.

A job that uses up its retries is **archived**, which means kept in Redis for
inspection. Archived jobs are not deleted. They can be re-run from the admin
API.

## Admin API

All routes require an admin JWT.

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/v1/admin/jobs` | Per-queue counts: pending, active, scheduled, retry, archived, processed/failed today and total, latency |
| GET | `/api/v1/admin/jobs/{queue}/tasks?state=archived&page=1&limit=20` | List jobs in one state (`pending`, `active`, `scheduled`, `retry`, `archived`, `completed`). Defaults to `archived`. |
| GET | `/api/v1/admin/jobs/{queue}/tasks/{id}` | One job: type, state, retries, last error, next run |
| POST | `/api/v1/admin/jobs/{queue}/tasks/{id}/run` | Re-run a retrying or archived job now. Returns `409` if it is already pending or active. |

## Monitoring

Prometheus metrics, exported from `/metrics`:

- `background_jobs_processed_total{task_type,status="succeeded"|"failed"}`, one per attempt
- `background_jobs_exhausted_total{task_type}`, jobs archived after their last retry
- `background_job_duration_seconds{task_type}`

Alerts in `monitoring/alerts/background_jobs.yml`:

- `BackgroundJobFailureRateHigh` fires when more than 20% of attempts fail for 10 minutes.
- `BackgroundJobsExhausted` fires on any archived job.
- `BackgroundJobsStalled` fires when nothing has been processed for 15 minutes even though jobs ran recently.

Every job also runs inside `jobs.RunTraced`, so each one gets its own trace span.

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `REDIS_URL` | `localhost:6379` | Shared with the cache |
| `JOB_WORKER_CONCURRENCY` | `10` | Jobs processed in parallel per process |
| `JOB_WORKER_DISABLED` | unset | `true` = this process only enqueues, so a separate worker deployment can process |

On `SIGINT` or `SIGTERM` the worker stops fetching jobs, waits for in-flight
jobs to finish (8s by default), and then the process exits.

## Adding a job

1. In `jobs/tasks`, add a type constant, a payload struct, a `NewXTask`
   constructor that sets queue, `MaxRetry` and `Timeout`, and a `HandleX`
   handler. Return `asynq.SkipRetry` for permanent errors.
2. Register it in `startJobWorker` with `worker.Handle(tasks.TypeX, tasks.HandleX(dep))`.
3. Enqueue it from the handler with a small interface (see `TaskEnqueuer` in
   `handlers/kyc.go`), and keep an inline fallback for when the queue is nil or
   enqueueing fails.
4. Test the handler with fakes, as in `jobs/tasks/tasks_test.go`.
   `jobs/worker_test.go` shows an end-to-end test against miniredis.

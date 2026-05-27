# AGENTS.md

Guidelines for `apps/backend`.

This app contains the self-hosted Go API server and the Docker backup runner.

## Scope

- `cmd/server`: HTTP API, auth, scheduler, SQLite, events, Docker orchestration, notifications.
- `cmd/runner`: ephemeral runner that executes one backup and reports back to the server.
- `internal/*`: API, auth, config, database, Docker executor, events, jobs, runner, scheduler, secrets, storage, telemetry.
- `migrations/*`: versioned SQLite schema changes.

## Go Rules

- Use `context.Context` for I/O and long-running work.
- Keep handlers, services, repositories, and external clients separate.
- Keep complex SQL and business logic out of HTTP handlers.
- Validate request input at the edge and return consistent JSON errors.
- Add useful error context and structured logs.
- Keep long operations outside SQLite transactions.
- Add a versioned SQL migration for schema changes.
- Keep GORM on SQLite for the MVP.
- Preserve SQLite settings such as WAL, foreign keys, busy timeout, and limited writers.

## Job States

Valid states:

```text
queued
claimed
preparing
exporting
uploading
verifying
completed
failed
cancelled
expired
```

Active states for concurrency are:

```text
queued
claimed
preparing
exporting
uploading
verifying
```

Do not skip states unless the job reaches a terminal error, cancellation, or expiration path.

## Docker Runner

- Each backup gets a new runner container named `convex-backup-runner-<job_id>`.
- Use `RUNNER_IMAGE` from server config, never a free-form UI payload.
- Apply CPU, memory, and timeout limits.
- Do not use privileged containers.
- Do not mount `/var/run/docker.sock` or sensitive host paths.
- Remove containers after completion unless failed-container retention is explicitly enabled.

The runner should create its work directories, run `convex export`, use the zip produced by Convex, write `manifest.json` and `logs.txt`, upload artifacts to S3/MinIO, report success or failure, and clean local files before exit.

Never log these values:

```text
CONVEX_SELF_HOSTED_ADMIN_KEY
S3_SECRET_ACCESS_KEY
RUNNER_TOKEN
SECRETS_ENCRYPTION_KEY
SESSION_SECRET
```

## API And Auth

- Keep error responses shaped as `{ "error": { "code": "...", "message": "..." } }`.
- Runner callbacks require `Authorization: Bearer <RUNNER_TOKEN>`.
- Use opaque sessions, not JWT.
- Store only session token hashes.
- Use HttpOnly cookies.
- Validate `Origin` for mutating cookie-based requests.
- Reject unexpected content types for JSON mutations.

## Tests

Prioritize tests for scheduling, job state transitions, retention, object keys, log sanitization, auth middleware, download URL signing, runner callbacks, and Docker executor behavior with mocks.

Before closing backend changes, run:

```bash
go test ./...
```

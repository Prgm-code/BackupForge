# Contributing to BackupForge

Thanks for helping build BackupForge. The project is young, intentionally
modular, and open to careful contributions.

BackupForge is a self-hosted backup control plane. The first supported backup
target is self-hosted Convex, but the design is meant to grow toward multiple
runner types for databases, BaaS platforms, and similar stateful services.

## Contribution Principles

- Keep BackupForge self-hosted.
- Keep SQLite as the backend source of truth.
- Keep backup execution in short-lived runners, not inside the web UI.
- Do not introduce PostgreSQL, Kubernetes, or Convex as BackupForge's own
  backend unless there is an explicit project decision.
- Do not add endpoints that execute arbitrary shell commands.
- Do not let users configure arbitrary Docker images from the UI.
- Do not mount `/var/run/docker.sock` into runner containers.
- Do not run runner containers as privileged.
- Do not log secrets or send complete secret values to the frontend.
- Keep API contract changes synchronized across backend, frontend, and OpenAPI.

## Good First Contribution Areas

- Documentation improvements.
- Reproducible local setup fixes.
- UI polish for existing workflows.
- Backend tests around job state transitions and scheduler behavior.
- Frontend tests around API errors, real-time updates, and form flows.
- Better OpenAPI descriptions and examples.
- Production deployment examples.
- New runner proposals with a clear threat model and restore story.

## Development Setup

Install dependencies from the repository root:

```bash
pnpm install
```

Build the current Convex runner image:

```bash
pnpm --dir apps/backend run build:runner
```

Start MinIO:

```bash
pnpm --dir apps/backend run minio
```

Start the backend:

```bash
pnpm run backend:server
```

Start the frontend:

```bash
pnpm run frontend:dev
```

The frontend runs at `http://localhost:3000`. The local Go server runs at
`http://localhost:18080`.

## Required Checks

Run the relevant checks before opening a pull request.

For backend changes:

```bash
pnpm run backend:test
```

For frontend changes:

```bash
pnpm run frontend:check
pnpm run frontend:test
pnpm run frontend:build
```

For API contract changes, also verify:

- handlers and validation are updated
- frontend API client/types are updated
- `apps/backend/docs/openapi.yaml` is updated
- setup, login, list, create, update, and error responses still match the UI

## Manual Test Checklist

Use this checklist when your change touches user-visible behavior:

- Create the first admin.
- Log in and log out.
- Create a project.
- Create or edit a deployment.
- Create or edit a backup policy.
- Trigger a manual backup.
- Watch the backup status update through the UI.
- Confirm REST refresh still works if SSE reconnects.
- Confirm artifacts show bucket, object key, size, and checksum metadata.
- Generate a temporary artifact download URL.
- Confirm secrets, runner tokens, and signed URLs are not exposed in logs or
  browser storage.

For scheduler changes, also test:

- policy `next_run_at` calculation
- disabled policies
- deployment-level concurrency limits
- global concurrency limits
- retry or failure behavior, if touched

## Backend Guidelines

- Keep Go code in `apps/backend`.
- Keep migrations versioned in `apps/backend/migrations`.
- Prefer explicit state transitions for backup jobs.
- Keep runner-facing endpoints narrow and token scoped.
- Keep configuration in environment variables and document new variables in
  `apps/backend/.env.example`.
- Prefer focused tests for state machines, schedulers, storage behavior, and
  security-sensitive helpers.

## Frontend Guidelines

- Keep frontend code in `apps/frontend`.
- Use pnpm as the only JavaScript package manager.
- Use TanStack Start, React, TypeScript, Tailwind CSS, and the existing UI
  component patterns.
- Keep sessions in backend HttpOnly cookies.
- Never store JWTs, runner tokens, signed URLs, admin keys, or deployment
  secrets in `localStorage` or similar browser storage.
- Use Biome through `pnpm run frontend:check`.

## Adding a New Backup Runner Type

Runner work should start with a proposal or issue unless it is very small.

A good runner proposal should explain:

- target system and supported versions
- required credentials and how they should be stored
- exact backup command or API flow
- produced artifacts and expected content types
- restore process or restore-drill plan
- timeout behavior
- concurrency limits
- error states
- whether file storage or object storage is included
- security risks and isolation assumptions

Implementation should keep the same shape as the current Convex runner path:

- the server creates jobs and policies
- the server launches a short-lived runner
- the runner gets only the configuration it needs
- the runner reports status and logs back to the server
- artifacts are uploaded to S3-compatible storage
- the backend records metadata and checksums

## Pull Request Checklist

Before requesting review:

- Keep the change focused.
- Add or update tests for changed behavior.
- Update documentation for new workflows or environment variables.
- Update OpenAPI when the API changes.
- Avoid unrelated formatting churn.
- Confirm no secrets, local databases, backup artifacts, binaries, or
  `node_modules` files are included.
- Explain the user-visible behavior and testing performed in the PR description.

## Reporting Security Issues

Please do not open a public issue for a vulnerability that could expose secrets,
runner tokens, signed URLs, backup artifacts, or host access.

Use the repository's private security reporting channel if one is available. If
there is no private channel yet, contact the maintainer privately before
publishing details.

## License

By contributing, you agree that your contribution will be licensed under the MIT
License.

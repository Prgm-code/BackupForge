# BackupForge Orchestrator

Self-hosted Go backend for Convex backups executed by ephemeral Docker runners.

## Development

Run the API server with hot reload:

```bash
air
```

By default the Air config uses `HTTP_ADDR=:18080` and `./data/backup-control.db`
for local development. Override any value with environment variables or a local
`.env` file.

If Air is not installed:

```bash
go install github.com/air-verse/air@latest
```

Build local images:

```bash
sh scripts/build-runner.sh
sh scripts/build-server.sh
```

Start MinIO for local S3-compatible storage:

```bash
docker compose -f docker/docker-compose.minio.yml up -d
```

When running the Go server directly on the host, point it at MinIO through the
published port:

```bash
S3_ENDPOINT=http://localhost:9000 \
S3_REGION=us-east-1 \
S3_BUCKET=convex-backups \
S3_ACCESS_KEY_ID=minioadmin \
S3_SECRET_ACCESS_KEY=minioadmin \
S3_FORCE_PATH_STYLE=true \
go run ./cmd/server
```

If runner containers must reach services published on the Docker host during
local development, set `RUNNER_ALLOW_HOST_GATEWAY=true`. Keep it disabled in
production unless you have a documented admin-approved need for host egress.

The server requires a reachable Docker engine by default. For UI or API-only
development without real backup execution, set `ALLOW_MOCK_DOCKER=true`; never
use that setting in production.

Deployment `convex_url` values are accepted when they use `https` and do not
point at localhost, private, or link-local targets. For intentional private
self-hosted Convex endpoints, set `ALLOW_PRIVATE_CONVEX_URLS=true`.

Start the server container separately:

```bash
docker compose -f docker/docker-compose.yml up --build
```

API documentation is served by the backend:

```text
http://localhost:18080/docs
http://localhost:18080/openapi.yaml
```

When running with Docker Compose, use port `8080` instead.

Create the first admin:

```bash
curl -X POST http://localhost:8080/api/setup/admin \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","name":"Admin","password":"change-me-now"}' \
  -c cookies.txt
```

The runner image must be built as `convex-backup-runner:local` before a backup job can run.

# BackupForge Frontend

TanStack Start UI for the BackupForge orchestrator.

## Commands

Run from the repository root:

```bash
pnpm run frontend:dev
pnpm run frontend:build
pnpm run frontend:test
pnpm run frontend:check
```

Run inside `apps/frontend`:

```bash
pnpm run dev
pnpm run build
pnpm run test
pnpm run check
```

## API

Local development proxies `/api`, `/healthz`, `/readyz`, `/docs`, and `/openapi.yaml` to `http://localhost:18080`.

Production uses same-origin API paths unless `VITE_BACKUPFORGE_API_BASE_URL` is set.

## Security

Sessions are handled through backend HttpOnly cookies. The frontend does not store session tokens, admin keys, runner tokens, signed URLs, or other secrets in browser storage.

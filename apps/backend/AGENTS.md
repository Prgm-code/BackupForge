# AGENTS.md

Instrucciones especificas para `apps/backend`.

Este paquete contiene el backend Go self-hosted y el runner Docker de BackupForge.

## Estructura

```text
apps/backend/
├── cmd/
│   ├── server/
│   └── runner/
├── internal/
│   ├── api/
│   ├── auth/
│   ├── config/
│   ├── db/
│   ├── dockerexec/
│   ├── events/
│   ├── jobs/
│   ├── notifications/
│   ├── runner/
│   ├── scheduler/
│   ├── secrets/
│   ├── storage/
│   └── telemetry/
├── migrations/
├── docker/
├── docs/
└── scripts/
```

## Comandos

```bash
go run ./cmd/server
go test ./...
air
sh scripts/build-runner.sh
sh scripts/build-server.sh
docker compose -f docker/docker-compose.minio.yml up -d
docker compose -f docker/docker-compose.yml up --build
```

## Go y arquitectura

- Usar `context.Context` en operaciones IO.
- Separar handlers, servicios y repositorios.
- No mezclar SQL complejo dentro de handlers.
- Validar inputs en handlers.
- Usar errores con contexto y respuestas JSON consistentes.
- Usar logs estructurados.
- Mantener operaciones largas fuera de transacciones SQLite.
- Agregar migraciones SQL versionadas cuando cambie el esquema.
- Mantener GORM sobre SQLite como decision MVP.
- Activar `WAL`, `foreign_keys` y `busy_timeout`.
- Limitar writers de SQLite desde el pool de conexion.

## Estados de jobs

Estados validos:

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

No saltar estados arbitrariamente salvo errores terminales, cancelacion o expiracion.

Estados activos para concurrencia:

```text
queued
claimed
preparing
exporting
uploading
verifying
```

## Docker orchestration

- Cada backup usa un container runner nuevo.
- Nombre esperado: `convex-backup-runner-<job_id>`.
- Usar `RUNNER_IMAGE` desde config, no desde payload libre de UI.
- Aplicar limites de CPU, memoria y timeout.
- No usar `--privileged`.
- No montar `/var/run/docker.sock` en runners.
- No montar rutas sensibles del host.
- Remover containers al completar salvo `KEEP_FAILED_CONTAINERS=true` en fallos.

## Runner

El runner debe:

- Crear `/work/out`, `/work/artifacts` y `/work/tmp`.
- Ejecutar `convex export --path /work/out`.
- Agregar `--include-file-storage` cuando corresponda.
- Comprimir como `backup.zip`.
- Generar `manifest.json`.
- Subir `backup.zip`, `manifest.json` y `logs.txt` a S3/MinIO.
- Reportar `complete` o `fail` al server.
- Ejecutar cleanup local antes de finalizar.

Variables sensibles que nunca deben loguearse:

```text
CONVEX_SELF_HOSTED_ADMIN_KEY
S3_SECRET_ACCESS_KEY
RUNNER_TOKEN
SECRETS_ENCRYPTION_KEY
SESSION_SECRET
```

## API

Mantener errores con esta forma:

```json
{
  "error": {
    "code": "unauthorized",
    "message": "Unauthorized"
  }
}
```

Endpoints principales:

```text
POST /api/auth/login
POST /api/auth/logout
GET  /api/auth/me
GET  /api/auth/sessions
DELETE /api/auth/sessions/{id}
GET  /api/setup/status
POST /api/setup/admin
GET  /api/projects
POST /api/projects
GET  /api/deployments
POST /api/deployments
POST /api/deployments/{id}/backups
GET  /api/deployments/{id}/backups
GET  /api/backups/{id}
GET  /api/backups/{id}/download-url?artifact_type=backup_zip
POST /api/backups/{id}/cancel
GET  /api/deployments/{id}/policies
POST /api/deployments/{id}/policies
GET  /api/policies/{id}
PATCH /api/policies/{id}
DELETE /api/policies/{id}
POST /api/policies/{id}/enable
POST /api/policies/{id}/disable
GET  /api/events
GET  /healthz
GET  /readyz
POST /api/runner/jobs/{id}/progress
POST /api/runner/jobs/{id}/logs
POST /api/runner/jobs/{id}/complete
POST /api/runner/jobs/{id}/fail
```

Callbacks de runner requieren `Authorization: Bearer <RUNNER_TOKEN>`.

## Auth y CSRF

- Usar sesiones opacas, no JWT.
- Guardar solo `token_hash`.
- Cookies HttpOnly.
- En produccion, `__Host-backup_session` con `Secure`.
- En desarrollo, `backup_session` si no se configura otro nombre.
- Validar `Origin` en metodos mutativos si usan cookies.
- Rechazar content-types inesperados en mutaciones JSON.

## Tests minimos

Priorizar tests para:

- Calculo de `next_run_at`.
- Creacion de jobs por scheduler.
- Transiciones de estado.
- Retencion.
- Generacion de object keys.
- Sanitizacion de logs.
- Auth middleware.
- Firma de download URL.
- Docker executor con mock.

Antes de cerrar cambios Go, ejecutar `go test ./...` cuando sea viable.

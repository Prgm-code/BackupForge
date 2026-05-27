# AGENTS.md

Guia para agentes de IA y colaboradores que trabajen en BackupForge.

BackupForge es un monorepo self-hosted para controlar backups de Convex mediante un backend Go, runners Docker efimeros y una UI TanStack Start.

## Estructura actual del monorepo

```text
.
├── AGENTS.md
├── package.json
├── apps/
│   ├── backend/
│   │   ├── AGENTS.md
│   │   ├── cmd/
│   │   │   ├── server/
│   │   │   └── runner/
│   │   ├── internal/
│   │   ├── migrations/
│   │   ├── docker/
│   │   ├── docs/
│   │   ├── scripts/
│   │   ├── go.mod
│   │   └── README.md
│   └── frontend/
│       ├── AGENTS.md
│       ├── src/
│       ├── public/
│       ├── package.json
│       └── vite.config.ts
```

## Responsabilidades por app

`apps/backend` contiene el backend Go y produce dos binarios:

- `backup-server`: API HTTP, auth, SQLite, scheduler, SSE, notificaciones, Docker orchestration y auditoria.
- `backup-runner`: runner efimero que ejecuta `convex export`, empaqueta artefactos, sube a S3/MinIO y reporta al server.

`apps/frontend` contiene el frontend TanStack Start:

- UI de login/setup.
- Gestion de projects, deployments, policies y backups.
- Consumo de REST API y SSE.
- Sesiones mediante cookies HttpOnly.

## Stack

Backend:

- Go.
- GORM sobre SQLite.
- Migraciones SQL versionadas.
- Docker SDK para Go.
- chi para HTTP.
- SSE para tiempo real.
- MinIO / S3-compatible storage.
- SMTP mediante cola de `notification_events`.

Frontend:

- TanStack Start.
- React.
- TypeScript.
- Tailwind CSS.
- Biome.
- Cookies de sesion HttpOnly, nunca JWT en `localStorage`.

## Comandos de trabajo

Desde la raiz:

```bash
pnpm run frontend:dev
pnpm run frontend:build
pnpm run frontend:test
pnpm run frontend:check
pnpm run backend:test
pnpm run backend:server
```

Desde `apps/backend`:

```bash
air
go run ./cmd/server
go test ./...
sh scripts/build-runner.sh
sh scripts/build-server.sh
docker compose -f docker/docker-compose.minio.yml up -d
docker compose -f docker/docker-compose.yml up --build
```

Desde `apps/frontend`:

```bash
pnpm run dev
pnpm run build
pnpm run test
pnpm run check
```

## Arquitectura

Separar claramente:

```text
backup-server
  API, auth, scheduler, SQLite, eventos, notificaciones, Docker orchestration

backup-runner
  contenedor efimero que ejecuta un backup concreto

MinIO/S3
  almacenamiento de backup.zip, manifest.json y logs.txt

web
  interfaz TanStack Start que consulta REST y escucha SSE
```

El backend Go controla los backups, pero el runner ejecuta el comando real.

## Reglas de monorepo

- Usar pnpm como unico package manager de JavaScript/TypeScript.
- Mantener un solo lockfile de Node en la raiz: `pnpm-lock.yaml`.
- No mezclar codigo Go en `apps/frontend` ni codigo frontend en `apps/backend`.
- Documentar variables de entorno en el README o `.env.example` de la app correspondiente.
- Si un cambio afecta contrato API, actualizar backend, frontend y OpenAPI en el mismo cambio.
- No commitear `node_modules`, bases SQLite locales, binarios, artefactos de backup ni secretos.
- Preferir comandos desde la raiz solo como wrappers; la fuente de verdad de cada paquete vive dentro de su carpeta.

## Seguridad y producto

- Mantener el diseno self-hosted.
- SQLite es la fuente de verdad del backend.
- No introducir PostgreSQL salvo instruccion explicita.
- No introducir Convex como backend de la app.
- No cambiar a Kubernetes salvo que se solicite.
- No crear endpoints que acepten comandos shell arbitrarios.
- No permitir imagenes Docker arbitrarias desde la UI.
- No montar `/var/run/docker.sock` en runners.
- No lanzar containers privileged.
- No loguear secretos ni devolverlos completos al frontend.
- No guardar signed URLs permanentes.



## Definicion de exito MVP

El MVP es funcional si:

- Un usuario puede crear el primer admin e iniciar sesion.
- Puede registrar un deployment self-hosted de Convex.
- Puede lanzar un backup manual desde UI o API.
- El backend crea un `backup_job`.
- El backend lanza un container runner local.
- El runner ejecuta `convex export`.
- El runner sube `backup.zip`, `manifest.json` y `logs.txt` a S3/MinIO.
- El backend guarda artifacts con `bucket`, `object_key`, `size_bytes` y `sha256`.
- La UI muestra estado actualizado via REST/SSE.
- El usuario puede generar una URL temporal de descarga.

## Instrucciones por carpeta

Las reglas especificas viven en:

- `apps/backend/AGENTS.md`
- `apps/frontend/AGENTS.md`

Al modificar archivos dentro de esas carpetas, seguir primero el AGENTS local y luego este archivo raiz.

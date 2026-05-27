# AGENTS.md

Instrucciones especificas para `apps/frontend`.

Este paquete contiene la UI TanStack Start de BackupForge.

## Comandos

```bash
pnpm run dev
pnpm run build
pnpm run test
pnpm run lint
pnpm run format
pnpm run check
```

## Stack

- TanStack Start.
- React.
- TypeScript.
- Tailwind CSS.
- Biome.
- lucide-react para iconos.

## Integracion con backend

- Consumir la API del orchestrator mediante HTTP JSON.
- Usar cookies de sesion HttpOnly enviadas por el backend.
- No guardar tokens ni secretos en `localStorage`.
- Para SSE, usar `GET /api/events`; SSE no es fuente de verdad, al reconectar consultar REST.
- No mostrar secretos completos; usar valores enmascarados cuando haga falta.

## UX del producto

BackupForge es una herramienta operacional. La UI debe sentirse sobria, clara y eficiente:

- Priorizar densidad legible, tablas, filtros y estados escaneables.
- Evitar landing pages de marketing cuando se pida funcionalidad.
- Usar iconos en botones de herramientas cuando exista un icono lucide adecuado.
- Mantener controles completos para workflows esperados: setup, login, projects, deployments, policies, jobs, artifacts y logs.
- No explicar visualmente la app con textos largos dentro de la UI si el flujo puede ser autoevidente.
- Evitar tarjetas anidadas.
- Revisar que textos no se solapen en mobile y desktop.

## Calidad

- Mantener tipos estrictos para payloads de API.
- Centralizar cliente HTTP y manejo de errores.
- Tratar `401` y `403` de forma consistente.
- Agregar tests para flujos y componentes cuando el cambio toque comportamiento.
- Ejecutar `pnpm run check` y `pnpm run build` cuando sea viable antes de cerrar cambios frontend.

# AGENTS.md

Guidelines for `apps/frontend`.

This app is the TanStack Start React UI for BackupForge.

## Scope

- `src/routes`: route files for setup, login, dashboard, projects, deployments, backups, and settings.
- `src/components`: shared product components and UI primitives.
- `src/lib/api`: typed REST client, endpoints, API errors, and API types.
- `src/lib/query`: TanStack Query keys, hooks, mutations, cache helpers, and realtime updates.
- `src/lib/store`: small client-side UI state.
- `src/__tests__`: frontend tests.

## Frontend Rules

- Use TanStack Start and TanStack Router idiomatically.
- Keep route data, URL search params, loaded data, and UI state clearly synchronized.
- Store filters, search, pagination, tabs, and view state in the URL when the state should survive refresh or sharing.
- Avoid effects for state that can be derived from props, loaders, query data, or search params.
- Keep domain logic out of purely visual components.
- Keep components small, typed, and focused.
- Extract repeated behavior to hooks, helpers, or the relevant `src/lib` module.
- Prefer existing UI primitives in `src/components/ui` before adding new ones.
- Use HttpOnly cookie sessions through the API. Never store JWTs or secrets in `localStorage`.

## Styling

- Use Tailwind CSS and the existing design language.
- Keep app screens dense, clear, and operational rather than marketing-oriented.
- Use lucide icons for icon buttons when a suitable icon exists.
- Keep text responsive and prevent button, table, and card content from overflowing.
- Avoid broad visual redesigns when the task only needs a focused component or flow change.

## Tests And Checks

Before closing frontend changes, run the most relevant command:

```bash
pnpm run check
pnpm run test
pnpm run build
```

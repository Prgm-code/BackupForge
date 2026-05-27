FROM node:22-bookworm-slim AS build

WORKDIR /app
RUN corepack enable

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/frontend/package.json apps/frontend/package.json
RUN pnpm install --filter backupforge-frontend... --frozen-lockfile

COPY apps/frontend apps/frontend

WORKDIR /app/apps/frontend
ARG VITE_BACKUPFORGE_API_BASE_URL=
ENV VITE_BACKUPFORGE_API_BASE_URL=$VITE_BACKUPFORGE_API_BASE_URL
RUN pnpm run build

FROM node:22-bookworm-slim

WORKDIR /app
ENV HOST=0.0.0.0
ENV PORT=3000
ENV NODE_ENV=production

COPY --from=build /app/apps/frontend/.output ./.output

EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]

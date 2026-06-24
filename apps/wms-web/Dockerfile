# syntax=docker/dockerfile:1
# Build context: repo root
FROM node:22-alpine AS base
ENV PNPM_HOME="/pnpm"
ENV PATH="$PNPM_HOME:$PATH"
RUN corepack enable

# ---- deps ----
FROM base AS deps
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/wms-web/package.json ./apps/wms-web/
COPY libs/ts/ui/package.json ./libs/ts/ui/
COPY libs/tsbuf/package.json ./libs/tsbuf/
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
    pnpm install --frozen-lockfile

# ---- builder ----
FROM deps AS builder
WORKDIR /app
COPY tsconfig.base.json ./
COPY apps/wms-web ./apps/wms-web
COPY libs/ts ./libs/ts
COPY libs/tsbuf ./libs/tsbuf
# Bake placeholder values so entrypoint.sh can substitute real values at container startup.
# These override any .env file (which is excluded from the build context via .dockerignore).
ENV NEXT_PUBLIC_IAM_API_URL=__NEXT_PUBLIC_IAM_API_URL__
ENV NEXT_PUBLIC_IAM_WEB_URL=__NEXT_PUBLIC_IAM_WEB_URL__
ENV NEXT_PUBLIC_PERSIST_ACCESS_TOKEN=__NEXT_PUBLIC_PERSIST_ACCESS_TOKEN__
RUN cd apps/wms-web && pnpm build

# ---- runner ----
FROM base AS runner
WORKDIR /app
ENV NODE_ENV=production
RUN addgroup --system --gid 1001 nodejs \
 && adduser --system --uid 1001 nextjs

COPY --from=builder /app/apps/wms-web/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/apps/wms-web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/wms-web/.next/static ./.next/static
COPY --chown=nextjs:nodejs apps/wms-web/docker-entrypoint.sh ./entrypoint.sh
RUN chmod +x ./entrypoint.sh

USER nextjs
EXPOSE 3000
ENTRYPOINT ["./entrypoint.sh"]

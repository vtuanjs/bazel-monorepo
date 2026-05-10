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
COPY apps/web/package.json ./apps/web/
COPY libs/ts/ui/package.json ./libs/ts/ui/
COPY libs/ts/api-client/package.json ./libs/ts/api-client/
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
    pnpm install --frozen-lockfile

# ---- builder ----
FROM deps AS builder
WORKDIR /app
COPY tsconfig.base.json ./
COPY apps/web ./apps/web
COPY libs/ts ./libs/ts
# Bake placeholder values so entrypoint.sh can substitute real values at container startup.
# These override any .env file (which is excluded from the build context via .dockerignore).
ENV NEXT_PUBLIC_API_URL=__NEXT_PUBLIC_API_URL__
RUN cd apps/web && pnpm build

# ---- runner ----
FROM base AS runner
WORKDIR /app
ENV NODE_ENV=production
RUN addgroup --system --gid 1001 nodejs \
 && adduser --system --uid 1001 nextjs

COPY --from=builder /app/apps/web/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/static ./.next/static
COPY --chown=nextjs:nodejs apps/web/docker-entrypoint.sh ./entrypoint.sh
RUN chmod +x ./entrypoint.sh

USER nextjs
EXPOSE 3000
ENTRYPOINT ["./entrypoint.sh"]

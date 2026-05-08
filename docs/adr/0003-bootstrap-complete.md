# ADR 0003: Bootstrap Complete

**Status:** Accepted
**Date:** 2026-05-07
**Author:** @vtuanjsorg/platform

## Context

This ADR records the completion of the initial monorepo bootstrap. It documents what was built, what was intentionally deferred, and what comes next.

## What was built (Phases 1–9)

| Phase | Description | Status |
|-------|-------------|--------|
| 1 | Foundation (toolchain, Bazel, Docker Compose) | ✅ Complete |
| 2 | First Go service: api-gateway | ✅ Complete |
| 3 | First TS app: Next.js web + UI library | ✅ Complete |
| 4 | Proto contracts: payments/v1 | ✅ Complete |
| 5 | Database migrations with goose | ✅ Complete |
| 6 | Terraform infrastructure | ⏭️ Skipped (no cloud provider) |
| 7 | CI/CD with affected-service detection | ✅ Complete |
| 8 | Multi-team scaffolding (payments, identity) | ✅ Complete |
| 9 | Documentation finalization | ✅ Complete |

## Known gaps

1. **Infrastructure (Phase 6)**: Terraform infra skipped. Resume when AWS credentials and state bucket are available.
2. **Bazel TS builds**: TypeScript apps use pnpm as primary build path. Bazel TS targets are scaffolded but not wired up end-to-end.
3. **buf_lint_test / buf_breaking_test**: Skipped for now due to rules_buf 0.3.0 compatibility. Re-enable when verified.
4. **Real JWT validation**: `pkg-auth` ships a NoOpValidator. Replace with real JWT validation before production.
5. **payments migrate subcommand**: payments and identity services need the same migrate subcommand as api-gateway (Phase 5 pattern) wired up.

## Next steps

1. Configure AWS and run Phase 6 (Terraform)
2. Open test PRs to verify CODEOWNERS routing and CI
3. Wire up real JWT validation in `libs/go/pkg-auth`
4. Add identity proto contract (`proto/identity/v1/`)
5. Add `migrate` subcommand to payments and identity services

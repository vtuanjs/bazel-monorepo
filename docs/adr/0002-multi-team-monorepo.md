# ADR 0002: Multi-Team Monorepo Structure

**Status:** Accepted
**Date:** 2026-05-07
**Author:** @vtuanjsorg/platform

## Context

As the organization scales beyond a single platform team, we need a clear model for how multiple teams collaborate in a single monorepo without blocking each other.

## Decision

We adopt the following multi-team model:

### 1. Open code with CODEOWNERS routing

All code in the monorepo is readable by all engineers. Team boundaries are enforced at merge time via `.github/CODEOWNERS` — not by access control. This enables cross-team visibility and contribution while maintaining clear ownership.

### 2. Proto contracts for cross-team runtime communication

All cross-team service-to-service communication is defined in `proto/`. A team owns their proto package and coordinates breaking changes with consumers (tracked in `CODEOWNERS`).

### 3. Shared libraries with stability commitments

Cross-cutting concerns (auth, telemetry, database) are shared libraries in `libs/go/` and `libs/ts/`. Each library documents its stability level. Breaking changes require ADR and coordination.

### 4. Platform-as-enabler model

The platform team owns the build system, CI, and shared infrastructure. They are not a gatekeeper for product work. Teams ship independently within their domain.

### 5. Per-service database ownership

Each service owns its own database schema and migrations. Cross-service data flows through proto APIs. No shared schemas.

## Teams

| Team | Handles | Owns |
|------|---------|------|
| platform | @vtuanjsorg/platform | api-gateway, build, CI, shared libs |
| payments | @vtuanjsorg/payments | payments service, billing, proto/payments/ |
| identity | @vtuanjsorg/identity | identity service, pkg-auth, proto/identity/ |
| frontend | @vtuanjsorg/frontend | web app, UI lib, TS client |

## Consequences

- Engineers can read and contribute across team boundaries
- CI automatically routes PRs to the correct reviewers
- Teams ship independently without coordinating deploys
- Proto changes require coordination between producer and consumer teams

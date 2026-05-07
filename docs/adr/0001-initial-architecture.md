# ADR-0001: Initial Architecture

## Status
Accepted (2026-05-07)

## Context
Bootstrapping a polyglot monorepo for the vtuanjsorg organization. Need a build system,
toolchain manager, container build approach, IaC tool, and multi-team ownership model.

## Decision
- Build system: Bazel (bzlmod — MODULE.bazel, not WORKSPACE)
- Container builds: rules_oci (not rules_docker)
- TypeScript: aspect_rules_js + aspect_rules_ts
- Toolchain management: mise
- Infrastructure: Terraform (deferred — infra phase skipped for now)
- All Go imports: github.com/vtuanjsorg/...
- All TS packages: @vtuanjsorg/...
- Multi-team ownership: .github/CODEOWNERS
- Deploy strategy: affected-only via bazel query rdeps

## Consequences
- Engineers install mise once; all tool versions pinned in mise.toml.
- Go BUILD files maintained by gazelle (run after any import changes).
- Generated proto Go code is never committed; generated TS code always is.
- Infrastructure (Terraform) deferred to a later phase.

## Alternatives considered
- Turborepo: rejected — weak polyglot dependency tracking.
- Nx: rejected — feature overlap without better polyglot story.
- WORKSPACE (Bazel): rejected — superseded by bzlmod.
- rules_docker: rejected — deprecated in favor of rules_oci.

# Changelog

All notable changes to this project will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This file is updated automatically by the release process. Do not edit manually.

---

## [Unreleased]

### Added
- Initial monorepo bootstrap (Phases 1–9)
- api-gateway service (Go, port 8080)
- payments service (Go, port 8082)
- identity service (Go, port 8081)
- web app (Next.js 14, TypeScript)
- Shared UI component library (`@vtuanjsorg/ui`)
- Proto contracts for payments (`proto/payments/v1/`)
- Generated TypeScript client (`@vtuanjsorg/api-client`)
- Database migration framework (goose)
- Full CI/CD pipeline with affected-service detection
- Multi-team CODEOWNERS routing

---
paths:
  - "go.mod"
  - "go.sum"
  - "MODULE.bazel"
---

# Go Dependency Rules

## Toolchain constraint

Current Go toolchain: **1.24.3** (`go_sdk.download` in `MODULE.bazel`)
Current rules_go: **0.50.1** — does not support Go 1.25 (released after rules_go 0.50.1)

## Before upgrading any package

1. Check the package's own `go.mod` — its `go` directive must be ≤ 1.24.3
2. After `go get`, run `head -3 go.mod` — if `go mod tidy` bumped the directive above 1.24.3, downgrade the offending dep
3. Test build: `bazel build //libs/go/pkg-telemetry:pkg-telemetry` to catch transitive violations early

## Known safe pinned versions (Go 1.24-compatible)

| Package | Safe version |
|---|---|
| `golang.org/x/sys` | ≤ v0.28.0 |
| `golang.org/x/sync` | ≤ v0.10.0 |
| `golang.org/x/net` | ≤ v0.32.0 |
| `golang.org/x/text` | ≤ v0.21.0 |
| `go.opentelemetry.io/otel` | v1.33.0 |
| `google.golang.org/grpc` | v1.68.0 |
| `google.golang.org/genproto/googleapis/rpc` | v0.0.0-20241209162323-e6fa225c2576 |

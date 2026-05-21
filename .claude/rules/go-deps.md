---
paths:
  - "go.mod"
  - "go.sum"
  - "MODULE.bazel"
---

# Go Dependency Rules

## Toolchain constraint

Current Go toolchain: **1.24.3** (`go_sdk.download` in `MODULE.bazel`)
Current rules_go: **0.50.1** — does not support Go 1.25+; rules_go 0.51+ builders also fail with Go 1.25 SDK (`GOEXPERIMENT coverageredesign` removed in Go 1.25)

Note: `go.mod` may say `go 1.25.8` (the locally-installed Go version via mise), but Bazel uses the downloaded 1.24.3 SDK. All packages must be compatible with Go **1.24.3**.

## Before upgrading any package

1. Check the package's own `go.mod` — its `go` directive must be ≤ 1.24.3
2. After `go get`, run `head -3 go.mod` — if `go mod tidy` bumped the directive above 1.24.3, downgrade the offending dep
3. Run `bazel run //:gazelle && bazel build //...` to catch transitive violations early

## Known safe pinned versions (Go 1.24-compatible)

| Package | Safe version |
|---|---|
| `golang.org/x/sys` | ≤ v0.28.0 |
| `golang.org/x/sync` | ≤ v0.10.0 |
| `golang.org/x/net` | ≤ v0.32.0 |
| `golang.org/x/text` | ≤ v0.21.0 |
| `golang.org/x/crypto` | ≤ v0.30.0 |
| `go.opentelemetry.io/otel` | v1.33.0 |
| `google.golang.org/grpc` | v1.68.0 |
| `google.golang.org/genproto/googleapis/rpc` | v0.0.0-20241209162323-e6fa225c2576 |
| `connectrpc.com/connect` | ≤ v1.19.1 (v1.20.0 requires Go 1.25) |
| `github.com/jackc/pgx/v5` | ≤ v5.7.1 (v5.9.x requires sync ≥ v0.17.0 which requires Go 1.24+) |
| `github.com/spf13/viper` | ≤ v1.19.0 (v1.20.x pulls sys/net beyond safe ceiling) |

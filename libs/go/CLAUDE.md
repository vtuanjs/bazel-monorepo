# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

`libs/go` is a collection of standalone shared Go utility packages consumed by all services in the monorepo. Each package has a single responsibility and minimal inter-package dependencies. There are no individual `go.mod` files — all packages share the root `go.mod`.

## Package Reference

| Package | Key exports | Purpose |
|---|---|---|
| `api` | `NewRPCError(err)`, `ResOK[T](msg)` | Map internal errors to ConnectRPC responses |
| `auth` | `Validator`, `NoOpValidator`, `Claims` | Shared auth token validation interface |
| `chunk` | `Of[T](s, n)` | Split slices into chunks of size n |
| `crypto` | `Hash(plain)`, `Verify(plain, hash)` | bcrypt password hashing |
| `cserver` | `SetAuthClaims`, `UserIDFromCtx`, `OrgIDFromCtx`, `RequestIDFromCtx` | Store/retrieve auth + request metadata in context |
| `database` | `Connect(ctx, cfg)`, `LoadConfig()` | pgx connection pool from `DB_URL` env |
| `errs` | `NewXxxError()`, `Check()`, `IsCode()`, `IsKey()` | Typed error codes (see below) |
| `jwt` | `GenerateAccessToken`, `GenerateRefreshToken`, `ParseJTI` | HMAC-SHA256 JWT with access/refresh distinction |
| `must` | `Must[T](v, err)`, `OK(err)` | Panic helpers for init/startup code only |
| `retry` | `Do(maxAttempts, baseDelay, fn)` | Exponential backoff retry |
| `tracing` | `Init(ctx, cfg)`, `StartTracing(ctx, name)` | OpenTelemetry + Prometheus metrics |
| `transaction` | `WithTx(ctx, db, fn)`, `TxFromCtx(ctx)` | Context-scoped DB transactions with auto-retry |
| `val` | `Or[T](vals...)`, `PtrStr/Int32/Int64/Bool/Float64(v)`, `DerefStr/Int32/Int64/Bool/Float64(v, fallback)` | Generic/typed pointer and zero-value helpers |
| `buf/iam/v1` | Generated ConnectRPC stubs | IAM service proto bindings |
| `buf/payments/v1` | Generated ConnectRPC stubs | Payments service proto bindings |

## Error System (`errs`)

All domain errors must use the typed `errs` package. Error codes:

```
CodeValidationError, CodeNotFoundError, CodeUnauthorizedError, CodeForbiddenError,
CodeDuplicateError, CodeConflictError, CodeTimeoutError, CodeInternalError,
CodeTransactionError, CodeCancelledError, CodeAbortedError, CodeRetryableError
```

Use `errs.Check(err)` to unwrap an `*errs.Error`, `errs.IsCode(err, code)` to test by code, and `errs.IsKey(err, key)` for key-based disambiguation. Never use string matching on error messages.

## Transaction Pattern

`transaction.WithTx` automatically:
- Reuses an existing `*sql.Tx` from context (no nesting)
- Retries on PostgreSQL serialization failures (`40001`) and deadlocks (`40P01`) up to 3 times with exponential backoff (10ms base)

Handlers that need transaction-awareness should call `transaction.TxFromCtx(ctx)` to get the active `*sql.Tx`, if any.

## Context Values (`cserver`)

All context keys use a private `ctxKey` iota type to avoid collisions. Setters return a new `context.Context`. Getters return zero values (empty string / nil slice) on a miss — never panic.

## Auth Package Stability

`libs/go/auth` follows semver — adding fields to `Claims` is backward compatible, changing the `Validator` interface signature requires coordinating all consumers. Owner: `@vtuanjsorg/identity`.

## Conventions

- Accept `context.Context` as the first parameter on every exported function that may block or perform I/O.
- Use `must` **only** in package `init()` or `main()` startup paths — never in request handlers.
- Context value keys must be unexported types (not `string`) to prevent collisions.
- Wrap third-party errors with `%w` before returning from a lib function.
- `buf/` is generated code — do not edit it by hand; regenerate with `bazel build //proto/...`.
---
name: kafka-consumer
description: Scaffold a Kafka consumer for a Go service — a transport/consumer.go that subscribes to topics, decodes records to domain types, and persists via a usecase command. TRIGGERS: add kafka consumer, consume a topic, subscribe to topic, handle kafka events, process events from kafka, event consumer.
argument-hint: "<module> <topic(s) to consume, e.g. iam.audit-log>"
---

# Kafka Consumer Scaffold

Adds a consumer for **$ARGUMENTS** following the **`log`** module's `transport/consumer.go` (the reference implementation).

**Read first** — this skill is the workflow; conventions live in the rule + canonical code, do not duplicate them:
- `.claude/rules/go-code-style.md` → **Event-driven / Kafka** — the must-follow checklist (handler return semantics, batch-vs-single-message retry, event-payload types, cross-module local-struct contracts, outbox).
- Canonical consumer: `apps/iam-service/internal/modules/log/transport/consumer.go` (+ `consumer_test.go`); wiring in `cmd/api/main.go`.
- `apps/<domain>-service/CLAUDE.md` — module boundaries.

## Decide first

- **Topic(s) + group ID** — both come from `internal/constants` (`TopicX`, `GroupIDXConsumer`); add the constants if absent, never inline string literals.
- **Handler shape per topic** — *batch* (`handleBatch` pulls via `next()` until `batchSize` or `ok=false`, then one insert; **not** retryable) vs *single-message* (`handleX`, ignores `next`; safe to set `SubscriptionOptions{MaxAttempts, AttemptDelay}`). See the reference for which to pick.
- **Where the records land** — if they persist to a *new* aggregate, run the **new-module** skill first (and **sqlc-writer** for the insert query, often a bulk insert); if an existing usecase command already accepts the domain type, just inject its `<Module>CommandPort`.
- **Cross-module event?** — if the topic is owned by another module, declare a **local** unexported struct mirroring only the JSON fields you need (no cross-module import) — only the topic name + JSON shape are the shared contract.

## Files to hand-write

Package = `transport`. Module path prefix: `github.com/vtuanjsorg/monorepo/apps/<domain>-service/internal/modules/<module>`.

- `internal/constants/*.go` — `Topic<X>` + `GroupID<X>Consumer` constants (if not already present).
- `transport/consumer.go`:
  - `type Consumer struct{ cmd domain.<Module>CommandPort; subscriber kafka.Subscriber }` + `NewConsumer(cmd, subscriber) *Consumer`.
  - `Run(ctx) error` → `return kafka.RunSubscriptions(ctx, c.subscriber, []kafka.Subscription{ … })` (one entry per topic; set `Options` only on single-message handlers).
  - one handler method per subscription, `func(ctx, msg kafka.Message, next kafka.NextFunc) error`; malformed payload → log + `return nil` (skip/ack); best-effort persistence → log insert failure + `return nil`; only an unrecoverable `next()` read error returns the error.
  - the event-payload type (`<X>Event`, JSON-tagged, in `domain`) + a `To<Aggregate>()` mapper, or the cross-module local mirror struct.

## Wire into the service

Edit `apps/<domain>-service/cmd/api/main.go` — guard on the optional subscriber and run each consumer in its own goroutine (mirror the existing audit-log block):
```go
if kafkaSubscriber != nil {
    <m>Consumer := <module>transport.NewConsumer(<m>Cmd, kafkaSubscriber)
    go func() {
        if err := <m>Consumer.Run(ctx); err != nil && ctx.Err() == nil {
            slog.Error("<module> consumer: exited", "err", err)
        }
    }()
}
```
(If `kafkaSubscriber`/`kafkaPublisher` aren't constructed yet, add the optional `kafka.New(...)` block — see the existing one in `cmd/api/main.go`.)

## Tests

`transport/consumer_test.go` — inject `kafkamock.NewMockSubscriber` + the command-port mock; test each handler directly with a hand-built `kafka.Message` and a stub `NextFunc`. Cover: single message, batched-via-next, malformed-skipped, insert-fails-still-acks (returns nil), next-fails-returns-error, and `Run` subscribing to every topic. Mirror `log/transport/consumer_test.go`; see `.claude/rules/go-test-style.md`.

## Order of operations

1. Add `Topic`/`GroupID` constants.
2. Persistence target ready? If new aggregate → **new-module** (+ **sqlc-writer**); else identify the existing `<Module>CommandPort`.
3. Write `transport/consumer.go` (+ event-payload/mirror type).
4. Wire `main.go`.
5. `bazel run //:gazelle` → `bazel build //apps/<domain>-service/...`.
6. Write `consumer_test.go` → `bazel test //apps/<domain>-service/...`.

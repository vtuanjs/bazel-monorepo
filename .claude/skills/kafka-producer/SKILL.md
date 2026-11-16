---
name: kafka-producer
description: Publish a Kafka event from a Go usecase or interceptor — best-effort, nil-safe, after-commit. Defines the event payload type + topic constant and wires a kafka.Publisher. TRIGGERS: publish kafka event, emit an event, produce to kafka, send event to topic, add event publishing, fire domain event.
argument-hint: "<module> <event, e.g. UserRegistered>"
---

# Kafka Producer Scaffold

Adds event publishing for **$ARGUMENTS**. The canonical **direct-publish** example is the audit-log interceptor (`middlewares/audit_log_interceptor.go`, `NewAuditLogger` / `publishAuditLog`). Note: the `user` module (`usecase/registration.go`, `RegisterUser`) is the canonical **outbox** example, not direct publish — see the decision section below.

**Read first** — this skill is the workflow; conventions live in the rule + canonical code, do not duplicate them:
- `.claude/rules/go-code-style.md` → **Event-driven / Kafka** — the must-follow checklist (nil-safe, publish-after-commit, log-and-continue, event-payload types, outbox alternative).
- Canonical direct producer: `middlewares/audit_log_interceptor.go` (`NewAuditLogger` / `publishAuditLog`); wiring in `cmd/api/main.go`. Canonical outbox producer: `user/usecase/registration.go` (`RegisterUser`) + `event_store/outbox_event.go`.

## Decide first — direct publish vs outbox

- **Best-effort direct publish** (this skill's default): fine when a dropped event on a process crash between commit and publish is acceptable (notifications, audit, analytics).
- **Transactional outbox** — if delivery **must** commit atomically with the DB write, do **not** use this skill's publish step. Use the `event_store` module + `libs/go/outboxevent.OutboxEvents.Insert(ctx, dbtx, …)` inside the same `WithTx`, and let the Debezium relay ship it. Canonical: `event_store/outbox_event.go`.

## Files to hand-write (direct-publish path)

- `domain/<event>.go` (or in `domain/<module>.go`) — `type <X>Event struct{ … `json:"…"` }`, JSON-tagged, **additive-only**; plus a `Topic<X>` constant.
- `usecase/abtraction.go` — add `publisher kafka.Publisher` to the `command` struct (document `// optional; nil disables event publishing`) and thread it through `NewCommand(…, publisher kafka.Publisher)`.
- `usecase/<flow>.go` — after the write commits (never inside `WithTx`), call a small `publish<X>` helper:
  - guard `if c.publisher == nil { return }`;
  - `json.Marshal` the `<X>Event`; on marshal/publish error `slog.Error` and **return** (never fail the business call);
  - `c.publisher.Publish(ctx, kafka.Message{Topic: domain.Topic<X>, Key: []byte(<aggregateID>), Value: payload})` — `Key` = aggregate id for per-entity ordering.

  (Interceptor variant: build the event in the interceptor and publish after `next(ctx, req)`, nil-publisher = no-op — mirror `middleware.NewAuditLogger`.)

## Wire into the service

Edit `apps/<domain>-service/cmd/api/main.go` — construct the optional client once and pass `kafkaPublisher` into `NewCommand`:
```go
var kafkaPublisher kafka.Publisher
if len(cfg.Kafka.Brokers) > 0 {
    kafkaClient := kafka.New(kafka.Config{Brokers: cfg.Kafka.Brokers})
    defer kafkaClient.Close()
    kafkaPublisher = kafkaClient
}
<m>Cmd := <module>uc.NewCommand(pool, <m>Postgres, kafkaPublisher)
```

## Tests

Inject `kafkamock.MockPublisher`; assert `Publish` is called with the expected `Topic`/`Key` on the happy path, and that a **nil** publisher is a safe no-op (the call still succeeds). A publish error must not fail the usecase. See `.claude/rules/go-test-style.md`.

## Order of operations

1. Decide direct-publish vs outbox (above). For outbox, stop here and follow the outbox reference.
2. Define `<X>Event` + `Topic<X>` constant.
3. Add `kafka.Publisher` to the command + `NewCommand`; write the `publish<X>` helper; call it after commit.
4. Wire `main.go`.
5. `bazel run //:gazelle` → `bazel build //apps/<domain>-service/...`.
6. Add/extend unit tests → `bazel test //apps/<domain>-service/...`.

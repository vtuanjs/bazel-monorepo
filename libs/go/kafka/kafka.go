// Package kafka is a thin, interface-first wrapper around segmentio/kafka-go.
//
// Application code depends only on the interfaces declared here (Publisher,
// Subscriber, Client) — never on kafka-go directly — so the transport can be
// swapped (e.g. for the in-memory fake in libs/go/testutil) in tests.
//
//go:generate mockgen -source=kafka.go -destination=./mock/kafka.go -package=mock
package kafka

import (
	"context"
	"time"
)

// PublishMessage is the input for Publish — callers only provide Topic, Key, and Value.
// Context headers are propagated automatically by the client.
type PublishMessage struct {
	Topic string
	Key   string
	Value []byte
}

// Message is a consumed Kafka record. Partition, Offset, Time, and Headers are
// populated by the client on consume and not used on the publish path.
type Message struct {
	Topic     string
	Key       []byte
	Value     []byte
	Headers   map[string]string
	Partition int
	Offset    int64
	Time      time.Time
}

// Handler processes a consumed message. The first message of each invocation is
// passed as msg; the handler may pull further messages from the same partition
// via next to assemble a batch (see NextFunc).
//
// When Handler returns nil the offset of the most recently delivered message
// (msg, or the last one returned by next) is committed — acking it and every
// earlier offset on the partition. Returning an error leaves the offsets
// uncommitted, so the messages are redelivered.
type Handler func(ctx context.Context, msg Message, next NextFunc) error

// NextFunc fetches the next buffered message on the subscription so a Handler
// can build a batch. ok is false when no further message arrives within the
// fetch window (the handler should stop batching and return). err is non-nil
// only on an unrecoverable read error. Every message returned by NextFunc is
// included in the offset committed when the Handler returns nil.
type NextFunc func() (msg Message, ok bool, err error)

// SubscribeConfig configures a single consumer subscription.
type SubscribeConfig struct {
	Topic   string
	GroupID string
}

// Publisher writes messages to Kafka.
type Publisher interface {
	// Publish sends messages asynchronously: it returns once the records are
	// enqueued in the writer, not when the broker acknowledges them. Delivery
	// failures surface via the client's error logger, not this call's return.
	Publish(ctx context.Context, msgs ...PublishMessage) error
}

// Subscriber reads messages from Kafka. Subscribe blocks until ctx is cancelled
// (returning nil) or an unrecoverable read error occurs.
type Subscriber interface {
	// Subscribe dispatches messages to h and auto-commits the current offset
	// once h returns nil. h may pull additional messages via the next callback
	// to batch them under a single commit; a handler error leaves the offsets
	// uncommitted so the messages are redelivered.
	Subscribe(ctx context.Context, cfg SubscribeConfig, h Handler) error
}

// Client is a Publisher + Subscriber backed by a Kafka broker.
type Client interface {
	Publisher
	Subscriber
	// Ping verifies broker connectivity by dialing a broker and reading
	// cluster metadata. Unlike Publish (async, lazy), it round-trips to the
	// broker, so callers can fail fast at startup when Kafka is unreachable.
	Ping(ctx context.Context) error
	// Close flushes the writer and closes every open reader.
	Close() error
}

package testutil

import (
	"context"
	"sync"

	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
)

// InMemoryKafka is a fake kafka.Client for tests that need publish/subscribe
// round-trips without a real broker. Publish dispatches each message
// synchronously to every handler subscribed to its topic and records it in
// Published for assertions. Subscribe registers the handler and then blocks
// until ctx is cancelled, mirroring the real client — so call it in a
// goroutine, then Publish.
//
// Each delivery hands the handler a next callback that always reports ok=false
// (the fake delivers one message per Publish), so batching handlers simply
// process the single message and flush.
//
//	k := testutil.NewInMemoryKafka()
//	got := make(chan kafka.Message, 1)
//	go k.Subscribe(ctx, kafka.SubscribeConfig{Topic: "t"}, func(_ context.Context, m kafka.Message, _ kafka.NextFunc) error {
//	    got <- m; return nil
//	})
//	k.WaitForSubscribers("t", 1)        // avoid racing the goroutine
//	_ = k.Publish(ctx, kafka.PublishMessage{Topic: "t", Value: []byte("hi")})
//	msg := <-got
type InMemoryKafka struct {
	mu        sync.Mutex
	subs      map[string][]subscriber
	added     chan struct{} // signalled whenever a subscriber registers
	Published []kafka.PublishMessage
}

type subscriber struct {
	handler kafka.Handler
}

// NewInMemoryKafka returns a ready-to-use fake client.
func NewInMemoryKafka() *InMemoryKafka {
	return &InMemoryKafka{
		subs:  make(map[string][]subscriber),
		added: make(chan struct{}, 1),
	}
}

// noNext is the NextFunc handed to handlers by the fake: the fake delivers a
// single message per Publish, so there is never another message to batch.
func noNext() (kafka.Message, bool, error) { return kafka.Message{}, false, nil }

// Publish records the messages and delivers each to all topic subscribers.
func (k *InMemoryKafka) Publish(ctx context.Context, msgs ...kafka.PublishMessage) error {
	for _, m := range msgs {
		k.mu.Lock()
		k.Published = append(k.Published, m)
		subs := append([]subscriber(nil), k.subs[m.Topic]...)
		k.mu.Unlock()

		delivered := kafka.Message{Topic: m.Topic, Key: []byte(m.Key), Value: m.Value}
		for _, s := range subs {
			if s.handler != nil {
				_ = s.handler(ctx, delivered, noNext)
			}
		}
	}
	return nil
}

// Subscribe registers h for cfg.Topic and blocks until ctx is cancelled.
func (k *InMemoryKafka) Subscribe(ctx context.Context, cfg kafka.SubscribeConfig, h kafka.Handler) error {
	k.add(cfg.Topic, subscriber{handler: h})
	<-ctx.Done()
	return nil
}

// Ping always succeeds for the fake — there is no broker to reach.
func (k *InMemoryKafka) Ping(context.Context) error { return nil }

// Close is a no-op for the fake.
func (k *InMemoryKafka) Close() error { return nil }

// WaitForSubscribers blocks until at least n subscribers are registered for
// topic, so tests can publish without racing the subscribe goroutine.
func (k *InMemoryKafka) WaitForSubscribers(topic string, n int) {
	for {
		k.mu.Lock()
		count := len(k.subs[topic])
		k.mu.Unlock()
		if count >= n {
			return
		}
		<-k.added
	}
}

func (k *InMemoryKafka) add(topic string, s subscriber) {
	k.mu.Lock()
	k.subs[topic] = append(k.subs[topic], s)
	k.mu.Unlock()
	select {
	case k.added <- struct{}{}:
	default:
	}
}

// compile-time assertion that the fake satisfies the client interface.
var _ kafka.Client = (*InMemoryKafka)(nil)

package kafka

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	kgo "github.com/segmentio/kafka-go"
)

// nextFetchWindow bounds how long NextFunc waits for the next record before
// reporting ok=false, so a partially-filled batch is flushed instead of the
// handler blocking indefinitely on a quiet topic.
const nextFetchWindow = time.Second

// Config configures a Client. Brokers is required; Logger defaults to
// slog.Default() when nil.
type Config struct {
	Brokers []string
	Logger  *slog.Logger
}

// client implements Client over kafka-go. A single async Writer is shared by
// all Publish calls; each Subscribe owns its own Reader, all of which are
// tracked so Close can shut them down.
type client struct {
	brokers []string
	logger  *slog.Logger
	writer  *kgo.Writer
	dialer  *kgo.Dialer

	mu      sync.Mutex
	readers map[*kgo.Reader]struct{}
	closed  bool
}

// New returns a Client connected to cfg.Brokers. The underlying writer is
// asynchronous, so Publish never blocks on broker round-trips.
func New(cfg Config) Client {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	dialer := &kgo.Dialer{
		Timeout:   10 * time.Second,
		DualStack: true,
		KeepAlive: 30 * time.Second,
	}
	w := &kgo.Writer{
		Addr:                   kgo.TCP(cfg.Brokers...),
		Balancer:               &kgo.LeastBytes{},
		Async:                  true,
		AllowAutoTopicCreation: true,
		Transport: &kgo.Transport{
			DialTimeout: 10 * time.Second,
			IdleTimeout: 5 * time.Minute,
			MetadataTTL: 30 * time.Second,
		},
		Completion: func(msgs []kgo.Message, err error) {
			if err != nil {
				logger.Error("kafka: async delivery failed", "err", err, "count", len(msgs))
			}
		},
	}
	return &client{
		brokers: cfg.Brokers,
		logger:  logger,
		writer:  w,
		dialer:  dialer,
		readers: make(map[*kgo.Reader]struct{}),
	}
}

// Ping dials each configured broker in turn and reads cluster metadata,
// returning nil as soon as one responds. It returns an error only when no
// broker is reachable, so callers can fail fast at startup.
func (c *client) Ping(ctx context.Context) error {
	if len(c.brokers) == 0 {
		return errors.New("kafka: no brokers configured")
	}
	var errs []error
	for _, broker := range c.brokers {
		conn, err := kgo.DialContext(ctx, "tcp", broker)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		_, err = conn.Brokers()
		_ = conn.Close()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		return nil
	}
	return errors.Join(errs...)
}

func (c *client) Publish(ctx context.Context, msgs ...PublishMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	ctxHeaders := ContextToHeaders(ctx)
	out := make([]kgo.Message, len(msgs))
	for i, m := range msgs {
		var key []byte
		if m.Key != "" {
			key = []byte(m.Key)
		}
		out[i] = kgo.Message{
			Topic:   m.Topic,
			Key:     key,
			Value:   m.Value,
			Headers: toKafkaHeaders(ctxHeaders),
		}
	}
	// Async writer: WriteMessages returns as soon as the batch is enqueued.
	return c.writer.WriteMessages(ctx, out...)
}

func (c *client) Subscribe(ctx context.Context, cfg SubscribeConfig, h Handler) error {
	return c.consume(ctx, cfg, func(dctx context.Context, r *kgo.Reader, first kgo.Message) {
		// last tracks the most recently fetched message so the commit after a
		// successful handle acks the whole batch (its offset + every earlier one).
		last := first

		// next lets the handler pull more messages to batch. It waits up to
		// nextFetchWindow for the next record; an elapsed window (or shutdown)
		// yields ok=false so the handler flushes what it has.
		next := func() (Message, bool, error) {
			wctx, cancel := context.WithTimeout(ctx, nextFetchWindow)
			defer cancel()
			msg, err := r.FetchMessage(wctx)
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || errors.Is(err, kgo.ErrGroupClosed) {
					return Message{}, false, nil // no more right now → stop batching
				}
				return Message{}, false, err
			}
			last = msg
			return fromKafka(msg), true, nil
		}

		if err := h(dctx, fromKafka(first), next); err != nil {
			c.logger.Error("kafka: handler failed, offset not committed", "topic", cfg.Topic, "err", err)
			return // leave uncommitted → redelivered
		}
		// Auto-ack the current offset once the handler succeeds.
		if err := r.CommitMessages(ctx, last); err != nil && ctx.Err() == nil {
			c.logger.Error("kafka: commit failed", "topic", cfg.Topic, "err", err)
		}
	})
}

// consume runs the fetch loop behind Subscribe. It uses FetchMessage (which
// never auto-commits) so the offset is committed only by the dispatch callback,
// giving "commit after successful handle" semantics.
func (c *client) consume(ctx context.Context, cfg SubscribeConfig, dispatch func(context.Context, *kgo.Reader, kgo.Message)) error {
	r := kgo.NewReader(kgo.ReaderConfig{
		Brokers:           c.brokers,
		Topic:             cfg.Topic,
		GroupID:           cfg.GroupID,
		Dialer:            c.dialer,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
		RebalanceTimeout:  30 * time.Second,
	})
	if err := c.register(r); err != nil {
		_ = r.Close()
		return err
	}
	defer c.deregister(r)

	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, kgo.ErrGroupClosed) {
				return nil // graceful shutdown
			}
			return err
		}
		msgHeaders := make(map[string]string, len(msg.Headers))
		for _, h := range msg.Headers {
			msgHeaders[h.Key] = string(h.Value)
		}
		dispatch(HeadersToContext(ctx, msgHeaders), r, msg)
	}
}

func (c *client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	readers := make([]*kgo.Reader, 0, len(c.readers))
	for r := range c.readers {
		readers = append(readers, r)
	}
	c.readers = nil
	c.mu.Unlock()

	var errs []error
	for _, r := range readers {
		if err := r.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if err := c.writer.Close(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (c *client) register(r *kgo.Reader) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("kafka: client closed")
	}
	c.readers[r] = struct{}{}
	return nil
}

func (c *client) deregister(r *kgo.Reader) {
	c.mu.Lock()
	if c.readers != nil {
		delete(c.readers, r)
	}
	c.mu.Unlock()
	_ = r.Close()
}

func toKafkaHeaders(h map[string]string) []kgo.Header {
	if len(h) == 0 {
		return nil
	}
	out := make([]kgo.Header, 0, len(h))
	for k, v := range h {
		out = append(out, kgo.Header{Key: k, Value: []byte(v)})
	}
	return out
}

func fromKafka(m kgo.Message) Message {
	var headers map[string]string
	if len(m.Headers) > 0 {
		headers = make(map[string]string, len(m.Headers))
		for _, h := range m.Headers {
			headers[h.Key] = string(h.Value)
		}
	}
	return Message{
		Topic:     m.Topic,
		Key:       m.Key,
		Value:     m.Value,
		Headers:   headers,
		Partition: m.Partition,
		Offset:    m.Offset,
		Time:      m.Time,
	}
}

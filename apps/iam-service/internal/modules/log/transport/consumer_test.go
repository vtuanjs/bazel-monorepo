package transport

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
	mock_log_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	kafkamock "github.com/vtuanjsorg/monorepo/libs/go/kafka/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

// eventMsg marshals an event into a Kafka message for the audit topic.
func eventMsg(t *testing.T, event domain.AuditLogEvent) kafka.Message {
	t.Helper()
	payload, err := json.Marshal(event)
	assert.NoError(t, err)
	return kafka.Message{Topic: constants.TopicAuditLog, Key: []byte(event.ID), Value: payload}
}

// stubNext returns a NextFunc that yields msgs in order, then ok=false. If err
// is non-nil it is returned after the messages are exhausted.
func stubNext(msgs []kafka.Message, err error) kafka.NextFunc {
	i := 0
	return func() (kafka.Message, bool, error) {
		if i < len(msgs) {
			m := msgs[i]
			i++
			return m, true, nil
		}
		if err != nil {
			return kafka.Message{}, false, err
		}
		return kafka.Message{}, false, nil
	}
}

// noNext is a NextFunc that immediately reports no more messages.
func noNext() (kafka.Message, bool, error) { return kafka.Message{}, false, nil }

// slowNext returns a NextFunc that yields the same message forever, sleeping
// delay before each one. It never reports empty, so handleBatch can only stop
// on batchSize or its batch window.
func slowNext(msg kafka.Message, delay time.Duration) kafka.NextFunc {
	return func() (kafka.Message, bool, error) {
		time.Sleep(delay)
		return msg, true, nil
	}
}

func TestConsumer_handleBatch(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	newEvent := func(id string) domain.AuditLogEvent {
		return domain.AuditLogEvent{ID: id, TraceID: "trace-" + id, Status: "OK", Source: "iam"}
	}

	type testSuite struct {
		sut     *Consumer
		mockCmd *mock_log_domain.MockAuditLogCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockCmd := mock_log_domain.NewMockAuditLogCommandPort(ctrl)
		return &testSuite{
			sut:     NewConsumer(mockCmd, nil, logger.Noop()),
			mockCmd: mockCmd,
		}
	}

	t.Run("return nil and insert the single message when next is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		ev := newEvent("a")
		s.mockCmd.EXPECT().InsertAuditLog(ctx, gomock.Any()).
			Do(func(_ context.Context, logs []domain.AuditLog) {
				assert.Len(t, logs, 1)
				assert.Equal(t, "a", logs[0].ID)
			}).Return(nil)
		// act
		err := s.sut.handleBatch(ctx, eventMsg(t, ev), noNext)
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil and batch all messages pulled via next", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		first := eventMsg(t, newEvent("a"))
		rest := []kafka.Message{eventMsg(t, newEvent("b")), eventMsg(t, newEvent("c"))}
		s.mockCmd.EXPECT().InsertAuditLog(ctx, gomock.Any()).
			Do(func(_ context.Context, logs []domain.AuditLog) {
				assert.Len(t, logs, 3)
			}).Return(nil)
		// act
		err := s.sut.handleBatch(ctx, first, stubNext(rest, nil))
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil and skip the malformed message in a batch", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		first := eventMsg(t, newEvent("a"))
		rest := []kafka.Message{
			{Topic: constants.TopicAuditLog, Value: []byte("not-json")},
			eventMsg(t, newEvent("c")),
		}
		s.mockCmd.EXPECT().InsertAuditLog(ctx, gomock.Any()).
			Do(func(_ context.Context, logs []domain.AuditLog) {
				assert.Len(t, logs, 2) // malformed dropped, "a" and "c" kept
			}).Return(nil)
		// act
		err := s.sut.handleBatch(ctx, first, stubNext(rest, nil))
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil without inserting when the only message is malformed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — no InsertAuditLog expectation: it must not be called
		s := newSuite(ctrl)
		malformed := kafka.Message{Topic: constants.TopicAuditLog, Value: []byte("not-json")}
		// act
		err := s.sut.handleBatch(ctx, malformed, noNext)
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil and still ack when insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().InsertAuditLog(ctx, gomock.Any()).Return(errors.New("insert failed"))
		// act
		err := s.sut.handleBatch(ctx, eventMsg(t, newEvent("a")), noNext)
		// assert — best-effort: insert failure is swallowed so the offset still acks
		assert.Nil(t, err)
	})

	t.Run("return nil and flush a partial batch when the batch window elapses", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — next never reports empty and stays well under batchSize, so the
		// only thing that can end accumulation is the batch window.
		s := newSuite(ctrl)
		s.sut.batchWindow = 30 * time.Millisecond
		var got int
		s.mockCmd.EXPECT().InsertAuditLog(ctx, gomock.Any()).
			Do(func(_ context.Context, logs []domain.AuditLog) {
				got = len(logs)
			}).Return(nil)
		// act
		err := s.sut.handleBatch(ctx, eventMsg(t, newEvent("a")), slowNext(eventMsg(t, newEvent("b")), 5*time.Millisecond))
		// assert — flushed on the window, before reaching batchSize
		assert.Nil(t, err)
		assert.Greater(t, got, 0)
		assert.Less(t, got, batchSize)
	})

	t.Run("return error without inserting when next fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — no InsertAuditLog expectation: a read error aborts before flush
		s := newSuite(ctrl)
		readErr := errors.New("read failed")
		// act
		err := s.sut.handleBatch(ctx, eventMsg(t, newEvent("a")), stubNext(nil, readErr))
		// assert
		assert.ErrorIs(t, err, readErr)
	})
}

func TestConsumer_handleUserRegistered(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// The command is never called by this handler, so a nil port is fine.
	sut := NewConsumer(nil, nil, logger.Noop())

	t.Run("return nil when the event decodes", func(t *testing.T) {
		// arrange
		payload, err := json.Marshal(userRegisteredEvent{UserID: "u1", Email: "u1@example.com", Name: "U One"})
		assert.NoError(t, err)
		msg := kafka.Message{Topic: constants.TopicUserRegistered, Value: payload}
		// act
		err = sut.handleUserRegistered(ctx, msg, noNext)
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil when the payload is malformed", func(t *testing.T) {
		// arrange
		msg := kafka.Message{Topic: constants.TopicUserRegistered, Value: []byte("not-json")}
		// act
		err := sut.handleUserRegistered(ctx, msg, noNext)
		// assert — skipped and acked, never an error
		assert.Nil(t, err)
	})
}

func TestConsumer_Run(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("subscribe to both the audit log and user registered topics", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — both subscriptions end gracefully (nil), so each retry loop
		// exits after one call and Run returns nil.
		mockSub := kafkamock.NewMockSubscriber(ctrl)
		sut := NewConsumer(mock_log_domain.NewMockAuditLogCommandPort(ctrl), mockSub, logger.Noop())
		mockSub.EXPECT().Subscribe(gomock.Any(), kafka.SubscribeConfig{
			Topic:   constants.TopicAuditLog,
			GroupID: constants.GroupIDLogConsumer,
		}, gomock.Any()).Return(nil)
		mockSub.EXPECT().Subscribe(gomock.Any(), kafka.SubscribeConfig{
			Topic:   constants.TopicUserRegistered,
			GroupID: constants.GroupIDLogConsumer,
		}, gomock.Any()).Return(nil)
		// act
		err := sut.Run(ctx)
		// assert
		assert.Nil(t, err)
	})
}

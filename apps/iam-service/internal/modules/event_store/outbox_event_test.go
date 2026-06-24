package eventstore

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/mock/gomock"

	eventdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/event_store/db"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/event_store/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/outboxevent"
)

func TestMain(m *testing.M) {
	tp := sdktrace.NewTracerProvider()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	os.Exit(m.Run())
}

func TestOutboxEvents_Insert(t *testing.T) {
	t.Parallel()

	input := outboxevent.OutboxEventInsert{
		AggregateType: "test.topic",
		EventType:     "TestEvent",
		Payload:       map[string]string{"k": "v"},
	}

	t.Run("passes traceparent header when span is active", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		mockQ := mock.NewMockQuerier(ctrl)

		ctx, span := otel.Tracer("test").Start(context.Background(), "op")
		defer span.End()

		var captured eventdb.InsertOutboxEventParams
		mockQ.EXPECT().
			InsertOutboxEvent(gomock.Any(), gomock.Any(), gomock.Any()).
			Do(func(_ context.Context, _ eventdb.DBTX, arg eventdb.InsertOutboxEventParams) {
				captured = arg
			}).
			Return(nil)

		err := (&outboxEvents{q: mockQ}).Insert(ctx, nil, input)

		assert.NoError(t, err)
		assert.Regexp(t, `^00-[0-9a-f]{32}-[0-9a-f]{16}-[0-9a-f]{2}$`, captured.HeaderTraceparent)
		assert.Equal(t, span.SpanContext().TraceID().String(), captured.HeaderTraceparent[3:35])
		assert.Empty(t, captured.HeaderTracestate)
	})

	t.Run("empty trace headers when no span is active", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		mockQ := mock.NewMockQuerier(ctrl)

		var captured eventdb.InsertOutboxEventParams
		mockQ.EXPECT().
			InsertOutboxEvent(gomock.Any(), gomock.Any(), gomock.Any()).
			Do(func(_ context.Context, _ eventdb.DBTX, arg eventdb.InsertOutboxEventParams) {
				captured = arg
			}).
			Return(nil)

		err := (&outboxEvents{q: mockQ}).Insert(context.Background(), nil, input)

		assert.NoError(t, err)
		assert.Empty(t, captured.HeaderTraceparent)
		assert.Empty(t, captured.HeaderTracestate)
	})
}

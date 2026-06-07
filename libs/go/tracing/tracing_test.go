package tracing

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestInit_EmptyEndpointAndNoMetrics(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdown, err := Init(ctx, Config{
		ServiceName:  "test-service",
		OTLPEndpoint: "",
		MetricsPort:  "",
	})

	assert.NoError(t, err)
	assert.NotNil(t, shutdown)
	assert.NoError(t, shutdown(ctx))
}

func TestInit_EmptyServiceName(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdown, err := Init(ctx, Config{})
	assert.NoError(t, err)
	if shutdown != nil {
		_ = shutdown(ctx)
	}
}

func TestStartTracing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdown, err := Init(ctx, Config{ServiceName: "test"})
	assert.NoError(t, err)
	defer func() { _ = shutdown(ctx) }()

	t.Run("returns non-nil span", func(t *testing.T) {
		childCtx, span := StartTracing(ctx, "test-operation")
		assert.NotNil(t, span)
		assert.NotNil(t, childCtx)
		span.End()
	})

	t.Run("child context is different from parent", func(t *testing.T) {
		childCtx, span := StartTracing(ctx, "another-op")
		defer span.End()
		assert.NotEqual(t, ctx, childCtx)
	})
}

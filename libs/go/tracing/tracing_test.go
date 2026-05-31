package tracing_test

import (
	"context"
	"testing"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
)

func TestInit_EmptyEndpointAndNoMetrics(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdown, err := tracing.Init(ctx, tracing.Config{
		ServiceName:  "test-service",
		OTLPEndpoint: "",
		MetricsPort:  "",
	})

	if err != nil {
		t.Fatalf("Init returned unexpected error: %v", err)
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}

	if err := shutdown(ctx); err != nil {
		t.Fatalf("shutdown returned error: %v", err)
	}
}

func TestInit_EmptyServiceName(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdown, err := tracing.Init(ctx, tracing.Config{})
	if err != nil {
		t.Fatalf("Init with empty config returned unexpected error: %v", err)
	}
	if shutdown != nil {
		_ = shutdown(ctx)
	}
}

func TestStartTracing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shutdown, err := tracing.Init(ctx, tracing.Config{ServiceName: "test"})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = shutdown(ctx) }()

	t.Run("returns non-nil span", func(t *testing.T) {
		childCtx, span := tracing.StartTracing(ctx, "test-operation")
		if span == nil {
			t.Fatal("expected non-nil span")
		}
		if childCtx == nil {
			t.Fatal("expected non-nil child context")
		}
		span.End()
	})

	t.Run("child context is different from parent", func(t *testing.T) {
		childCtx, span := tracing.StartTracing(ctx, "another-op")
		defer span.End()
		if childCtx == ctx {
			t.Error("expected child context to differ from parent")
		}
	})
}

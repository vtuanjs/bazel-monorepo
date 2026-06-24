package kafka

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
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

func TestContextToHeaders(t *testing.T) {
	t.Parallel()

	t.Run("return empty map when context has no values", func(t *testing.T) {
		got := ContextToHeaders(context.Background())
		assert.Empty(t, got)
	})

	t.Run("inject traceparent when span is active", func(t *testing.T) {
		ctx, span := otel.Tracer("test").Start(context.Background(), "op")
		defer span.End()

		got := ContextToHeaders(ctx)

		assert.Regexp(t, `^00-[0-9a-f]{32}-[0-9a-f]{16}-[0-9a-f]{2}$`, got[HeaderTraceParent])
		assert.Equal(t, span.SpanContext().TraceID().String(), got[HeaderTraceParent][3:35])
	})

	t.Run("no traceparent when no active span", func(t *testing.T) {
		got := ContextToHeaders(context.Background())
		assert.NotContains(t, got, HeaderTraceParent)
		assert.NotContains(t, got, HeaderTraceState)
	})

	t.Run("include all auth claims when set", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "user-1", "jti-1", "admin")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "user-1", got[HeaderUserID])
		assert.Equal(t, "jti-1", got[HeaderJTI])
		assert.Equal(t, "admin", got[HeaderRole])
	})

	t.Run("include request id when set", func(t *testing.T) {
		ctx := cserver.SetRequestID(context.Background(), "req-123")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "req-123", got[HeaderRequestID])
	})

	t.Run("include org context when set", func(t *testing.T) {
		ctx := cserver.SetOrgContext(context.Background(), "org-1", "ORG_CODE", []string{"MEMBER", "BILLING"})
		got := ContextToHeaders(ctx)
		assert.Equal(t, "org-1", got[HeaderOrgID])
		assert.Equal(t, "ORG_CODE", got[HeaderOrgCode])
		assert.Equal(t, "MEMBER,BILLING", got[HeaderOrgRoles])
	})

	t.Run("omit empty values", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "user-1", "", "")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "user-1", got[HeaderUserID])
		assert.NotContains(t, got, HeaderJTI)
		assert.NotContains(t, got, HeaderRole)
	})
}

func TestHeadersToContext(t *testing.T) {
	t.Parallel()

	t.Run("return original context when headers empty", func(t *testing.T) {
		ctx := context.Background()
		got := HeadersToContext(ctx, nil)
		assert.Equal(t, ctx, got)
		got = HeadersToContext(ctx, map[string]string{})
		assert.Equal(t, ctx, got)
	})

	t.Run("restore auth claims", func(t *testing.T) {
		headers := map[string]string{
			HeaderUserID: "user-1",
			HeaderJTI:    "jti-1",
			HeaderRole:   "admin",
		}
		ctx := HeadersToContext(context.Background(), headers)
		assert.Equal(t, "user-1", cserver.UserIDFromCtx(ctx))
		assert.Equal(t, "jti-1", cserver.JTIFromCtx(ctx))
		assert.Equal(t, "admin", cserver.RoleFromCtx(ctx))
	})

	t.Run("restore request id", func(t *testing.T) {
		ctx := HeadersToContext(context.Background(), map[string]string{HeaderRequestID: "req-123"})
		assert.Equal(t, "req-123", cserver.RequestIDFromCtx(ctx))
	})

	t.Run("restore org context", func(t *testing.T) {
		headers := map[string]string{
			HeaderOrgID:    "org-1",
			HeaderOrgCode:  "ORG_CODE",
			HeaderOrgRoles: "MEMBER,BILLING",
		}
		ctx := HeadersToContext(context.Background(), headers)
		assert.Equal(t, "org-1", cserver.OrgIDFromCtx(ctx))
		assert.Equal(t, "ORG_CODE", cserver.OrgCodeFromCtx(ctx))
		assert.Equal(t, []string{"MEMBER", "BILLING"}, cserver.OrgRolesFromCtx(ctx))
	})

	t.Run("ignore unknown headers", func(t *testing.T) {
		ctx := HeadersToContext(context.Background(), map[string]string{"x-custom": "value"})
		assert.Empty(t, cserver.UserIDFromCtx(ctx))
		assert.Empty(t, cserver.RequestIDFromCtx(ctx))
	})

	t.Run("restore span context from traceparent header", func(t *testing.T) {
		ctx, span := otel.Tracer("test").Start(context.Background(), "op")
		defer span.End()

		headers := ContextToHeaders(ctx)
		restored := HeadersToContext(context.Background(), headers)

		sc := oteltrace.SpanContextFromContext(restored)
		assert.True(t, sc.IsValid())
		assert.True(t, sc.IsRemote())
		assert.Equal(t, span.SpanContext().TraceID(), sc.TraceID())
	})

	t.Run("no span context when traceparent header absent", func(t *testing.T) {
		ctx := HeadersToContext(context.Background(), map[string]string{HeaderRequestID: "req-1"})
		sc := oteltrace.SpanContextFromContext(ctx)
		assert.False(t, sc.IsValid())
	})

	t.Run("round-trip preserves all values including trace context", func(t *testing.T) {
		original, span := otel.Tracer("test").Start(context.Background(), "op")
		defer span.End()
		original = cserver.SetAuthClaims(original, "user-1", "jti-1", "admin")
		original = cserver.SetRequestID(original, "req-1")
		original = cserver.SetOrgContext(original, "org-1", "ORG_CODE", []string{"MEMBER", "BILLING"})

		headers := ContextToHeaders(original)
		restored := HeadersToContext(context.Background(), headers)

		assert.Equal(t, cserver.UserIDFromCtx(original), cserver.UserIDFromCtx(restored))
		assert.Equal(t, cserver.JTIFromCtx(original), cserver.JTIFromCtx(restored))
		assert.Equal(t, cserver.RoleFromCtx(original), cserver.RoleFromCtx(restored))
		assert.Equal(t, cserver.RequestIDFromCtx(original), cserver.RequestIDFromCtx(restored))
		assert.Equal(t, cserver.OrgIDFromCtx(original), cserver.OrgIDFromCtx(restored))
		assert.Equal(t, cserver.OrgCodeFromCtx(original), cserver.OrgCodeFromCtx(restored))
		assert.Equal(t, cserver.OrgRolesFromCtx(original), cserver.OrgRolesFromCtx(restored))
		sc := oteltrace.SpanContextFromContext(restored)
		assert.True(t, sc.IsValid())
		assert.Equal(t, span.SpanContext().TraceID(), sc.TraceID())
	})
}

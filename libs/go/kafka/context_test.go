package kafka

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestContextToHeaders(t *testing.T) {
	t.Parallel()

	t.Run("return empty map when context has no values", func(t *testing.T) {
		got := ContextToHeaders(context.Background())
		assert.Empty(t, got)
	})

	t.Run("include all auth claims when set", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "user-1", "jti-1", []string{"admin", "user"}, "admin")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "user-1", got[headerUserID])
		assert.Equal(t, "jti-1", got[headerJTI])
		assert.Equal(t, "admin,user", got[headerRoles])
		assert.Equal(t, "admin", got[headerRole])
	})

	t.Run("include request id when set", func(t *testing.T) {
		ctx := cserver.SetRequestID(context.Background(), "req-123")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "req-123", got[headerRequestID])
	})

	t.Run("include org context when set", func(t *testing.T) {
		ctx := cserver.SetOrgContext(context.Background(), "org-1", "ORG_CODE", "MEMBER")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "org-1", got[headerOrgID])
		assert.Equal(t, "ORG_CODE", got[headerOrgCode])
		assert.Equal(t, "MEMBER", got[headerOrgRole])
	})

	t.Run("omit empty values", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "user-1", "", nil, "")
		got := ContextToHeaders(ctx)
		assert.Equal(t, "user-1", got[headerUserID])
		assert.NotContains(t, got, headerJTI)
		assert.NotContains(t, got, headerRoles)
		assert.NotContains(t, got, headerRole)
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
			headerUserID: "user-1",
			headerJTI:    "jti-1",
			headerRoles:  "admin,user",
			headerRole:   "admin",
		}
		ctx := HeadersToContext(context.Background(), headers)
		assert.Equal(t, "user-1", cserver.UserIDFromCtx(ctx))
		assert.Equal(t, "jti-1", cserver.JTIFromCtx(ctx))
		assert.Equal(t, []string{"admin", "user"}, cserver.RolesFromCtx(ctx))
		assert.Equal(t, "admin", cserver.RoleFromCtx(ctx))
	})

	t.Run("restore request id", func(t *testing.T) {
		ctx := HeadersToContext(context.Background(), map[string]string{headerRequestID: "req-123"})
		assert.Equal(t, "req-123", cserver.RequestIDFromCtx(ctx))
	})

	t.Run("restore org context", func(t *testing.T) {
		headers := map[string]string{
			headerOrgID:   "org-1",
			headerOrgCode: "ORG_CODE",
			headerOrgRole: "MEMBER",
		}
		ctx := HeadersToContext(context.Background(), headers)
		assert.Equal(t, "org-1", cserver.OrgIDFromCtx(ctx))
		assert.Equal(t, "ORG_CODE", cserver.OrgCodeFromCtx(ctx))
		assert.Equal(t, "MEMBER", cserver.OrgRoleFromCtx(ctx))
	})

	t.Run("ignore unknown headers", func(t *testing.T) {
		ctx := HeadersToContext(context.Background(), map[string]string{"x-custom": "value"})
		assert.Empty(t, cserver.UserIDFromCtx(ctx))
		assert.Empty(t, cserver.RequestIDFromCtx(ctx))
	})

	t.Run("round-trip preserves all values", func(t *testing.T) {
		original := context.Background()
		original = cserver.SetAuthClaims(original, "user-1", "jti-1", []string{"admin"}, "admin")
		original = cserver.SetRequestID(original, "req-1")
		original = cserver.SetOrgContext(original, "org-1", "ORG_CODE", "MEMBER")

		headers := ContextToHeaders(original)
		restored := HeadersToContext(context.Background(), headers)

		assert.Equal(t, cserver.UserIDFromCtx(original), cserver.UserIDFromCtx(restored))
		assert.Equal(t, cserver.JTIFromCtx(original), cserver.JTIFromCtx(restored))
		assert.Equal(t, cserver.RolesFromCtx(original), cserver.RolesFromCtx(restored))
		assert.Equal(t, cserver.RoleFromCtx(original), cserver.RoleFromCtx(restored))
		assert.Equal(t, cserver.RequestIDFromCtx(original), cserver.RequestIDFromCtx(restored))
		assert.Equal(t, cserver.OrgIDFromCtx(original), cserver.OrgIDFromCtx(restored))
		assert.Equal(t, cserver.OrgCodeFromCtx(original), cserver.OrgCodeFromCtx(restored))
		assert.Equal(t, cserver.OrgRoleFromCtx(original), cserver.OrgRoleFromCtx(restored))
	})
}

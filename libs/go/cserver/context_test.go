package cserver_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestSetAuthClaims(t *testing.T) {
	t.Parallel()

	ctx := cserver.SetAuthClaims(context.Background(), "user-1", "jti-abc", []string{"admin", "user"})

	t.Run("UserIDFromCtx returns stored userID", func(t *testing.T) {
		assert.Equal(t, "user-1", cserver.UserIDFromCtx(ctx))
	})

	t.Run("JTIFromCtx returns stored jti", func(t *testing.T) {
		assert.Equal(t, "jti-abc", cserver.JTIFromCtx(ctx))
	})

	t.Run("RolesFromCtx returns stored roles", func(t *testing.T) {
		assert.Equal(t, []string{"admin", "user"}, cserver.RolesFromCtx(ctx))
	})
}

func TestGetters_EmptyContext(t *testing.T) {
	t.Parallel()

	bg := context.Background()

	t.Run("UserIDFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, cserver.UserIDFromCtx(bg))
	})

	t.Run("JTIFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, cserver.JTIFromCtx(bg))
	})

	t.Run("RolesFromCtx returns nil", func(t *testing.T) {
		assert.Nil(t, cserver.RolesFromCtx(bg))
	})

	t.Run("RequestIDFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, cserver.RequestIDFromCtx(bg))
	})

	t.Run("OrgIDFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, cserver.OrgIDFromCtx(bg))
	})
}

func TestSetRequestID(t *testing.T) {
	t.Parallel()

	ctx := cserver.SetRequestID(context.Background(), "req-123")
	assert.Equal(t, "req-123", cserver.RequestIDFromCtx(ctx))
}

func TestSetOrgID(t *testing.T) {
	t.Parallel()

	ctx := cserver.SetOrgID(context.Background(), "org-xyz")
	assert.Equal(t, "org-xyz", cserver.OrgIDFromCtx(ctx))
}

func TestContextChains_DoNotInterfere(t *testing.T) {
	t.Parallel()

	ctx1 := cserver.SetRequestID(context.Background(), "req-1")
	ctx2 := cserver.SetRequestID(context.Background(), "req-2")

	assert.Equal(t, "req-1", cserver.RequestIDFromCtx(ctx1))
	assert.Equal(t, "req-2", cserver.RequestIDFromCtx(ctx2))
}

func TestSetAuthClaims_OriginalContextUnchanged(t *testing.T) {
	t.Parallel()

	bg := context.Background()
	_ = cserver.SetAuthClaims(bg, "user", "jti", nil)

	assert.Empty(t, cserver.UserIDFromCtx(bg))
}

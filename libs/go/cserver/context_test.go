package cserver

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetAuthClaims(t *testing.T) {
	t.Parallel()

	ctx := SetAuthClaims(context.Background(), "user-1", "jti-abc", []string{"admin", "user"}, true)

	t.Run("UserIDFromCtx returns stored userID", func(t *testing.T) {
		assert.Equal(t, "user-1", UserIDFromCtx(ctx))
	})

	t.Run("JTIFromCtx returns stored jti", func(t *testing.T) {
		assert.Equal(t, "jti-abc", JTIFromCtx(ctx))
	})

	t.Run("RolesFromCtx returns stored roles", func(t *testing.T) {
		assert.Equal(t, []string{"admin", "user"}, RolesFromCtx(ctx))
	})

	t.Run("IsInternalFromCtx returns stored isInternal", func(t *testing.T) {
		assert.True(t, IsInternalFromCtx(ctx))
	})
}

func TestGetters_EmptyContext(t *testing.T) {
	t.Parallel()

	bg := context.Background()

	t.Run("UserIDFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, UserIDFromCtx(bg))
	})

	t.Run("JTIFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, JTIFromCtx(bg))
	})

	t.Run("RolesFromCtx returns nil", func(t *testing.T) {
		assert.Nil(t, RolesFromCtx(bg))
	})

	t.Run("RequestIDFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, RequestIDFromCtx(bg))
	})

	t.Run("OrgIDFromCtx returns empty string", func(t *testing.T) {
		assert.Empty(t, OrgIDFromCtx(bg))
	})

	t.Run("IsInternalFromCtx returns false", func(t *testing.T) {
		assert.False(t, IsInternalFromCtx(bg))
	})
}

func TestSetRequestID(t *testing.T) {
	t.Parallel()

	ctx := SetRequestID(context.Background(), "req-123")
	assert.Equal(t, "req-123", RequestIDFromCtx(ctx))
}

func TestSetOrgID(t *testing.T) {
	t.Parallel()

	ctx := SetOrgID(context.Background(), "org-xyz")
	assert.Equal(t, "org-xyz", OrgIDFromCtx(ctx))
}

func TestContextChains_DoNotInterfere(t *testing.T) {
	t.Parallel()

	ctx1 := SetRequestID(context.Background(), "req-1")
	ctx2 := SetRequestID(context.Background(), "req-2")

	assert.Equal(t, "req-1", RequestIDFromCtx(ctx1))
	assert.Equal(t, "req-2", RequestIDFromCtx(ctx2))
}

func TestSetAuthClaims_OriginalContextUnchanged(t *testing.T) {
	t.Parallel()

	bg := context.Background()
	_ = SetAuthClaims(bg, "user", "jti", nil, false)

	assert.Empty(t, UserIDFromCtx(bg))
}

package cserver_test

import (
	"context"
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestSetAuthClaims(t *testing.T) {
	t.Parallel()

	ctx := cserver.SetAuthClaims(context.Background(), "user-1", "jti-abc", []string{"admin", "user"})

	t.Run("UserIDFromCtx returns stored userID", func(t *testing.T) {
		if got := cserver.UserIDFromCtx(ctx); got != "user-1" {
			t.Fatalf("expected user-1, got %q", got)
		}
	})

	t.Run("JTIFromCtx returns stored jti", func(t *testing.T) {
		if got := cserver.JTIFromCtx(ctx); got != "jti-abc" {
			t.Fatalf("expected jti-abc, got %q", got)
		}
	})

	t.Run("RolesFromCtx returns stored roles", func(t *testing.T) {
		roles := cserver.RolesFromCtx(ctx)
		if len(roles) != 2 || roles[0] != "admin" || roles[1] != "user" {
			t.Fatalf("expected [admin user], got %v", roles)
		}
	})
}

func TestGetters_EmptyContext(t *testing.T) {
	t.Parallel()

	bg := context.Background()

	t.Run("UserIDFromCtx returns empty string", func(t *testing.T) {
		if got := cserver.UserIDFromCtx(bg); got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})

	t.Run("JTIFromCtx returns empty string", func(t *testing.T) {
		if got := cserver.JTIFromCtx(bg); got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})

	t.Run("RolesFromCtx returns nil", func(t *testing.T) {
		if got := cserver.RolesFromCtx(bg); got != nil {
			t.Fatalf("expected nil, got %v", got)
		}
	})

	t.Run("RequestIDFromCtx returns empty string", func(t *testing.T) {
		if got := cserver.RequestIDFromCtx(bg); got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})

	t.Run("OrgIDFromCtx returns empty string", func(t *testing.T) {
		if got := cserver.OrgIDFromCtx(bg); got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})
}

func TestSetRequestID(t *testing.T) {
	t.Parallel()

	ctx := cserver.SetRequestID(context.Background(), "req-123")
	if got := cserver.RequestIDFromCtx(ctx); got != "req-123" {
		t.Fatalf("expected req-123, got %q", got)
	}
}

func TestSetOrgID(t *testing.T) {
	t.Parallel()

	ctx := cserver.SetOrgID(context.Background(), "org-xyz")
	if got := cserver.OrgIDFromCtx(ctx); got != "org-xyz" {
		t.Fatalf("expected org-xyz, got %q", got)
	}
}

func TestContextChains_DoNotInterfere(t *testing.T) {
	t.Parallel()

	ctx1 := cserver.SetRequestID(context.Background(), "req-1")
	ctx2 := cserver.SetRequestID(context.Background(), "req-2")

	if got := cserver.RequestIDFromCtx(ctx1); got != "req-1" {
		t.Fatalf("ctx1: expected req-1, got %q", got)
	}
	if got := cserver.RequestIDFromCtx(ctx2); got != "req-2" {
		t.Fatalf("ctx2: expected req-2, got %q", got)
	}
}

func TestSetAuthClaims_OriginalContextUnchanged(t *testing.T) {
	t.Parallel()

	bg := context.Background()
	_ = cserver.SetAuthClaims(bg, "user", "jti", nil)

	if got := cserver.UserIDFromCtx(bg); got != "" {
		t.Fatalf("original context should not be modified, got userID=%q", got)
	}
}

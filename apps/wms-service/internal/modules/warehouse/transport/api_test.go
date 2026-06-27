package transport

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

func TestHandler_AllWarehouses(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil)

	t.Run("returns single warehouse from org context", func(t *testing.T) {
		ctx := context.Background()
		ctx = cserver.SetOrgContext(ctx, "org-123", "ORG_CODE", []string{})

		req := connect.NewRequest(&wmsv1.AllWarehousesRequest{})
		resp, err := h.AllWarehouses(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Len(t, resp.Msg.Warehouses, 1)

		wh := resp.Msg.Warehouses[0]
		assert.Equal(t, "org-123", wh.Id)
		assert.Equal(t, "ORG_CODE", wh.Code)
		assert.Equal(t, "ORG_CODE", wh.Name)
	})

	t.Run("returns empty org info when context has no org claims", func(t *testing.T) {
		ctx := context.Background()

		req := connect.NewRequest(&wmsv1.AllWarehousesRequest{})
		resp, err := h.AllWarehouses(ctx, req)

		require.NoError(t, err)
		require.Len(t, resp.Msg.Warehouses, 1)

		wh := resp.Msg.Warehouses[0]
		assert.Equal(t, "", wh.Id)
		assert.Equal(t, "", wh.Code)
	})
}

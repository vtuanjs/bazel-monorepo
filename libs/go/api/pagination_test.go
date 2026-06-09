package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	commonv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/common/v1"
)

func TestPaginateRequest(t *testing.T) {
	t.Parallel()

	t.Run("return zero skip, default limit, and empty offset when nil", func(t *testing.T) {
		skip, limit, offset := PaginateRequest(nil)
		assert.Equal(t, 0, skip)
		assert.Equal(t, 50, limit)
		assert.Equal(t, "", offset)
	})

	t.Run("return zero skip and default limit when all fields zero", func(t *testing.T) {
		skip, limit, offset := PaginateRequest(&commonv1.PaginationRequest{})
		assert.Equal(t, 0, skip)
		assert.Equal(t, 50, limit)
		assert.Equal(t, "", offset)
	})

	t.Run("return skip directly when skip > 0", func(t *testing.T) {
		skip, limit, _ := PaginateRequest(&commonv1.PaginationRequest{Skip: 20, Limit: 10})
		assert.Equal(t, 20, skip)
		assert.Equal(t, 10, limit)
	})

	t.Run("return skip derived from page when skip is zero and page > 1", func(t *testing.T) {
		skip, limit, _ := PaginateRequest(&commonv1.PaginationRequest{Page: 3, Limit: 10})
		assert.Equal(t, 20, skip)
		assert.Equal(t, 10, limit)
	})

	t.Run("return zero skip when page is 1", func(t *testing.T) {
		skip, limit, _ := PaginateRequest(&commonv1.PaginationRequest{Page: 1, Limit: 10})
		assert.Equal(t, 0, skip)
		assert.Equal(t, 10, limit)
	})

	t.Run("return offset from request", func(t *testing.T) {
		_, _, offset := PaginateRequest(&commonv1.PaginationRequest{Offset: "cursor-abc"})
		assert.Equal(t, "cursor-abc", offset)
	})
}

func TestPaginationResponse(t *testing.T) {
	t.Parallel()

	t.Run("return proto with correct total, skip, limit, and offset", func(t *testing.T) {
		resp := PaginationResponse(100, 20, 10, "cursor-abc")
		assert.Equal(t, int32(100), resp.Total)
		assert.Equal(t, int32(20), resp.Skip)
		assert.Equal(t, int32(10), resp.Limit)
		assert.Equal(t, "cursor-abc", resp.Offset)
	})
}

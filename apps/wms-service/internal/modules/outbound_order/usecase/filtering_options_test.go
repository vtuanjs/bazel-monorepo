package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	mock_outbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/mock"
)

func TestQuery_FilteringOptions(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return static wms_status and source enum values", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockRepo := mock_outbound_order_repo.NewMockQuerier(ctrl)
		sut := &query{q: mockRepo}
		// act
		wmsStatuses, sources := sut.FilteringOptions(ctx)
		// assert
		assert.Contains(t, wmsStatuses, "NEW")
		assert.Contains(t, wmsStatuses, "CANCELLED")
		assert.Contains(t, sources, "WMS")
		assert.Contains(t, sources, "OMS")
	})
}

package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	mock_outbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/mock"
)

func TestQuery_ShippingCarriers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return static third_party_logistic enum values", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockRepo := mock_outbound_order_repo.NewMockQuerier(ctrl)
		sut := &query{q: mockRepo}
		// act
		carriers := sut.ShippingCarriers(ctx)
		// assert
		assert.Contains(t, carriers, "GHN")
		assert.Contains(t, carriers, "LALAMOVE")
		assert.Len(t, carriers, 5)
	})
}

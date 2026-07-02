package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	mock_inbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/mock"
)

func TestQuery_CountInboundOrders(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_inbound_order_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.ListInboundOrdersInput{OrgID: "org-1"}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		total, err := s.sut.CountInboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Zero(t, total)
	})

	t.Run("return total when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(5), nil)
		// act
		total, err := s.sut.CountInboundOrders(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(5), total)
	})
}

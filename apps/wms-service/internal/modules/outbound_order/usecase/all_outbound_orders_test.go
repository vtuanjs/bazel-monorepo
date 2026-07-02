package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	mock_outbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/mock"
)

func TestQuery_AllOutboundOrders(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_outbound_order_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_outbound_order_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.ListOutboundOrdersInput{OrgID: "org-1"}

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().ListOutboundOrders(gomock.Any(), gomock.Any(), outbounddb.ListOutboundOrdersParams{
			OrgID: "org-1", Lmt: allOutboundOrdersLimit,
		}).Return(nil, errors.New("db error"))
		// act
		list, err := s.sut.AllOutboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, list)
	})

	t.Run("return capped unpaginated list when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().ListOutboundOrders(gomock.Any(), gomock.Any(), outbounddb.ListOutboundOrdersParams{
			OrgID: "org-1", Lmt: allOutboundOrdersLimit,
		}).Return([]outbounddb.OutboundOrder{{ID: "oo-1", OrgID: "org-1", Code: "OUT/001"}}, nil)
		// act
		list, err := s.sut.AllOutboundOrders(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Len(t, list, 1)
		assert.Equal(t, "oo-1", list[0].ID)
	})
}

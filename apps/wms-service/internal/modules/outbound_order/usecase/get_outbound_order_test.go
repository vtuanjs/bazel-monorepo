package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	mock_outbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetOutboundOrder(t *testing.T) {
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

	t.Run("return error when header lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetOutboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOutboundOrder(ctx, "oo-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when header is missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetOutboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetOutboundOrder(ctx, "oo-1", "org-1")
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeNotFoundError))
		assert.Nil(t, out)
	})

	t.Run("return error when item lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetOutboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(&outbounddb.OutboundOrder{ID: "oo-1", OrgID: "org-1"}, nil)
		s.mockRepo.EXPECT().ListOutboundOrderItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOutboundOrder(ctx, "oo-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return header with items when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetOutboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(&outbounddb.OutboundOrder{ID: "oo-1", OrgID: "org-1", Code: "OUT/001"}, nil)
		s.mockRepo.EXPECT().ListOutboundOrderItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return([]outbounddb.OutboundOrderItem{
			{ID: "item-1", OrgID: "org-1", OutboundOrderID: "oo-1", Seq: 1},
		}, nil)
		// act
		out, err := s.sut.GetOutboundOrder(ctx, "oo-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "oo-1", out.ID)
		assert.Len(t, out.Items, 1)
	})
}

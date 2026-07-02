package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	mock_inbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/mock"
)

func TestQuery_GetInboundOrder(t *testing.T) {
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

	t.Run("return error when lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), inbounddb.GetInboundOrderByIDParams{ID: "io-1", OrgID: "org-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetInboundOrder(ctx, "io-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetInboundOrder(ctx, "missing", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&inbounddb.InboundOrder{ID: "io-1", OrgID: "org-1", Code: "INB/001", WmsStatus: inbounddb.WmsStatusInboundNEW, Source: inbounddb.OrderSourceWMS}, nil)
		// act
		out, err := s.sut.GetInboundOrder(ctx, "io-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "io-1", out.ID)
		assert.Equal(t, "INB/001", out.Code)
		assert.Equal(t, "NEW", out.WMSStatus)
	})
}

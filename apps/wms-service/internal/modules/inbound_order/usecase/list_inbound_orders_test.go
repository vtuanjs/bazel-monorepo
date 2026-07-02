package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	mock_inbound_order_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/mock"
)

func TestQuery_ListInboundOrders(t *testing.T) {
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

	in := domain.ListInboundOrdersInput{OrgID: "org-1", Limit: 10, Offset: 0}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		list, total, err := s.sut.ListInboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, list)
		assert.Zero(t, total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		list, total, err := s.sut.ListInboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, list)
		assert.Zero(t, total)
	})

	t.Run("return paginated list when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
		s.mockRepo.EXPECT().ListInboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return([]inbounddb.InboundOrder{
			{ID: "io-1", OrgID: "org-1", Code: "INB/001"},
			{ID: "io-2", OrgID: "org-1", Code: "INB/002"},
		}, nil)
		// act
		list, total, err := s.sut.ListInboundOrders(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(2), total)
		assert.Len(t, list, 2)
		assert.Equal(t, "io-1", list[0].ID)
	})

	t.Run("apply wms_status and source filters", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		status := domain.InboundStatusAccepted
		source := domain.SourceOMS
		filtered := domain.ListInboundOrdersInput{OrgID: "org-1", Limit: 10, WMSStatus: &status, Source: &source}
		wantWmsStatus := inbounddb.WmsStatusInboundACCEPTED
		wantSource := inbounddb.OrderSourceOMS
		s.mockRepo.EXPECT().CountInboundOrders(gomock.Any(), gomock.Any(), inbounddb.CountInboundOrdersParams{
			OrgID: "org-1", WmsStatus: &wantWmsStatus, Source: &wantSource,
		}).Return(int64(0), nil)
		s.mockRepo.EXPECT().ListInboundOrders(gomock.Any(), gomock.Any(), inbounddb.ListInboundOrdersParams{
			OrgID: "org-1", WmsStatus: &wantWmsStatus, Source: &wantSource, Lmt: 10,
		}).Return(nil, nil)
		// act
		list, total, err := s.sut.ListInboundOrders(ctx, filtered)
		// assert
		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Empty(t, list)
	})
}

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

func TestQuery_ListOutboundOrders(t *testing.T) {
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

	in := domain.ListOutboundOrdersInput{OrgID: "org-1", Limit: 10, Offset: 0}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		list, total, err := s.sut.ListOutboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, list)
		assert.Zero(t, total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		list, total, err := s.sut.ListOutboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, list)
		assert.Zero(t, total)
	})

	t.Run("return paginated list when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
		s.mockRepo.EXPECT().ListOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return([]outbounddb.OutboundOrder{
			{ID: "oo-1", OrgID: "org-1", Code: "OUT/001"},
			{ID: "oo-2", OrgID: "org-1", Code: "OUT/002"},
		}, nil)
		// act
		list, total, err := s.sut.ListOutboundOrders(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(2), total)
		assert.Len(t, list, 2)
		assert.Equal(t, "oo-1", list[0].ID)
	})

	t.Run("apply wms_status and source filters", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		status := domain.OutboundStatusAccepted
		source := domain.SourceOMS
		filtered := domain.ListOutboundOrdersInput{OrgID: "org-1", Limit: 10, WMSStatus: &status, Source: &source}
		wantWmsStatus := outbounddb.WmsStatusOutboundACCEPTED
		wantSource := outbounddb.OrderSourceOMS
		s.mockRepo.EXPECT().CountOutboundOrders(gomock.Any(), gomock.Any(), outbounddb.CountOutboundOrdersParams{
			OrgID: "org-1", WmsStatus: &wantWmsStatus, Source: &wantSource,
		}).Return(int64(0), nil)
		s.mockRepo.EXPECT().ListOutboundOrders(gomock.Any(), gomock.Any(), outbounddb.ListOutboundOrdersParams{
			OrgID: "org-1", WmsStatus: &wantWmsStatus, Source: &wantSource, Lmt: 10,
		}).Return(nil, nil)
		// act
		list, total, err := s.sut.ListOutboundOrders(ctx, filtered)
		// assert
		assert.NoError(t, err)
		assert.Zero(t, total)
		assert.Empty(t, list)
	})
}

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

func TestQuery_CountOutboundOrders(t *testing.T) {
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

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		total, err := s.sut.CountOutboundOrders(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Zero(t, total)
	})

	t.Run("return total when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOutboundOrders(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(3), nil)
		// act
		total, err := s.sut.CountOutboundOrders(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(3), total)
	})
}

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

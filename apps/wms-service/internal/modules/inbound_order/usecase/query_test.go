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

func TestQuery_GetInboundOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_inbound_order_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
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

func TestQuery_GetInboundOrderDetail(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_inbound_order_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("return error when header lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetInboundOrderDetail(ctx, "io-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when header missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetInboundOrderDetail(ctx, "missing", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when items lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&inbounddb.InboundOrder{ID: "io-1", OrgID: "org-1"}, nil)
		s.mockRepo.EXPECT().ListInboundOrderItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetInboundOrderDetail(ctx, "io-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return header and items when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		codeVal := "SKU-1"
		s.mockRepo.EXPECT().GetInboundOrderByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&inbounddb.InboundOrder{ID: "io-1", OrgID: "org-1", Code: "INB/001"}, nil)
		s.mockRepo.EXPECT().ListInboundOrderItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]inbounddb.InboundOrderItem{{ID: "item-1", OrgID: "org-1", InboundOrderID: "io-1", Seq: 1, Code: &codeVal}}, nil)
		// act
		out, err := s.sut.GetInboundOrderDetail(ctx, "io-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "io-1", out.Header.ID)
		if assert.Len(t, out.Items, 1) {
			assert.Equal(t, "SKU-1", out.Items[0].Code)
		}
	})
}

func TestQuery_ListInboundOrders(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_inbound_order_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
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

func TestQuery_CountInboundOrders(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_inbound_order_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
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

func TestQuery_FilteringOptions(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return static wms_status and source enum values", func(t *testing.T) {
		sut := &Query{}
		// act
		wmsStatuses, sources := sut.FilteringOptions(ctx)
		// assert
		assert.ElementsMatch(t, []string{
			"DRAFT", "NEW", "RECEIVING", "RECEIVED", "IN_PROGRESS", "COMPLETED", "CANCELLED", "ACCEPTED",
		}, wmsStatuses)
		assert.ElementsMatch(t, []string{"WMS", "OMS"}, sources)
	})
}

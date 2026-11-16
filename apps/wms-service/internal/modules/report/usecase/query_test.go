package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	mock_report_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_OnHand(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_report_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_report_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.Filter{OrgID: "org-1", Limit: 20}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOnHand(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		out, total, err := s.sut.OnHand(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountOnHand(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListOnHand(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.OnHand(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return mapped rows when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		itemCode := "SKU-1"
		s.mockRepo.EXPECT().CountOnHand(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListOnHand(gomock.Any(), gomock.Any(), gomock.Any()).Return([]reportdb.ListOnHandRow{
			{ID: "inv-1", ItemCode: &itemCode, Quantity: decimal.NewFromInt(10)},
		}, nil)
		// act
		out, total, err := s.sut.OnHand(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "inv-1", out[0].ID)
		assert.Equal(t, "SKU-1", out[0].ItemCode)
		assert.Equal(t, 10.0, out[0].Quantity)
	})
}

func TestLikeParam(t *testing.T) {
	t.Parallel()

	t.Run("return nil when search is nil", func(t *testing.T) {
		assert.Nil(t, likeParam(nil))
	})

	t.Run("return nil when search is empty", func(t *testing.T) {
		empty := ""
		assert.Nil(t, likeParam(&empty))
	})

	t.Run("return wrapped term when search is set", func(t *testing.T) {
		term := "sku"
		got := likeParam(&term)
		assert.NotNil(t, got)
		assert.Equal(t, "%sku%", *got)
	})
}

func TestQuery_Summary(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_report_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_report_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.Filter{OrgID: "org-1"}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().SummaryByItem(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.Summary(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return aggregated totals when query succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		itemCode := "SKU-1"
		s.mockRepo.EXPECT().SummaryByItem(gomock.Any(), gomock.Any(), gomock.Any()).Return([]reportdb.SummaryByItemRow{
			{
				ItemCode:      &itemCode,
				TotalQuantity: decimal.NewFromInt(30),
				TotalVolume:   decimal.NewFromInt(5),
				TotalWeight:   decimal.NewFromInt(15),
			},
		}, nil)
		// act
		out, err := s.sut.Summary(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "SKU-1", out[0].ItemCode)
		assert.Equal(t, 30.0, out[0].TotalQuantity)
		assert.Equal(t, 5.0, out[0].TotalVolume)
		assert.Equal(t, 15.0, out[0].TotalWeight)
	})
}

func TestQuery_StockInOut(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_report_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_report_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.Filter{OrgID: "org-1"}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().StockInOutByItem(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.StockInOut(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return in/out totals when query succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		itemCode := "SKU-1"
		s.mockRepo.EXPECT().StockInOutByItem(gomock.Any(), gomock.Any(), gomock.Any()).Return([]reportdb.StockInOutByItemRow{
			{ItemCode: &itemCode, TotalIn: decimal.NewFromInt(20), TotalOut: decimal.NewFromInt(-8)},
		}, nil)
		// act
		out, err := s.sut.StockInOut(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "SKU-1", out[0].ItemCode)
		assert.Equal(t, 20.0, out[0].TotalIn)
		assert.Equal(t, -8.0, out[0].TotalOut)
	})
}

func TestQuery_ExpiryDate(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_report_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_report_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.Filter{OrgID: "org-1", Limit: 20}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountExpiryDate(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		out, total, err := s.sut.ExpiryDate(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountExpiryDate(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListExpiryDate(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.ExpiryDate(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return mapped rows when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		itemCode := "SKU-1"
		expiry := time.Now().Add(24 * time.Hour)
		s.mockRepo.EXPECT().CountExpiryDate(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListExpiryDate(gomock.Any(), gomock.Any(), gomock.Any()).Return([]reportdb.ListExpiryDateRow{
			{ID: "inv-1", ItemCode: &itemCode, Quantity: decimal.NewFromInt(5), ItemExpiryDate: &expiry},
		}, nil)
		// act
		out, total, err := s.sut.ExpiryDate(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "inv-1", out[0].ID)
		assert.Equal(t, &expiry, out[0].ItemExpiryDate)
	})
}

func TestQuery_Transaction(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_report_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_report_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.Filter{OrgID: "org-1", Limit: 20}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountTransactions(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		out, total, err := s.sut.Transaction(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountTransactions(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListTransactions(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.Transaction(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return mapped rows when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		itemCode := "SKU-1"
		now := time.Now()
		s.mockRepo.EXPECT().CountTransactions(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListTransactions(gomock.Any(), gomock.Any(), gomock.Any()).Return([]reportdb.ListTransactionsRow{
			{
				ID:            "trans-1",
				ItemCode:      &itemCode,
				Type:          reportdb.InventoryTransTypePICK,
				Quantity:      decimal.NewFromInt(-3),
				TransactionID: "tx-1",
				CreatedAt:     now,
			},
		}, nil)
		// act
		out, total, err := s.sut.Transaction(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "trans-1", out[0].ID)
		assert.Equal(t, "PICK", out[0].Type)
		assert.Equal(t, -3.0, out[0].Quantity)
	})
}

func TestTransTypeParam(t *testing.T) {
	t.Parallel()

	t.Run("return nil when type is nil", func(t *testing.T) {
		assert.Nil(t, transTypeParam(nil))
	})

	t.Run("return nil when type is empty", func(t *testing.T) {
		empty := ""
		assert.Nil(t, transTypeParam(&empty))
	})

	t.Run("return enum pointer when type is set", func(t *testing.T) {
		typ := "PICK"
		got := transTypeParam(&typ)
		assert.NotNil(t, got)
		assert.Equal(t, reportdb.InventoryTransTypePICK, *got)
	})
}

func TestQuery_ItemHistory(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_report_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_report_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockRepo}, mockRepo: mockRepo}
	}

	itemCode := "SKU-1"

	t.Run("return validation error when item_code is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, total, err := s.sut.ItemHistory(ctx, domain.Filter{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.True(t, errs.IsCode(err, errs.CodeValidationError))
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return validation error when item_code is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		empty := ""
		// act
		out, total, err := s.sut.ItemHistory(ctx, domain.Filter{OrgID: "org-1", ItemCode: &empty})
		// assert
		assert.Error(t, err)
		assert.True(t, errs.IsCode(err, errs.CodeValidationError))
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountItemHistory(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		out, total, err := s.sut.ItemHistory(ctx, domain.Filter{OrgID: "org-1", ItemCode: &itemCode, Limit: 20})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountItemHistory(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListItemHistory(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.ItemHistory(ctx, domain.Filter{OrgID: "org-1", ItemCode: &itemCode, Limit: 20})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return mapped rows when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		now := time.Now()
		s.mockRepo.EXPECT().CountItemHistory(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListItemHistory(gomock.Any(), gomock.Any(), gomock.Any()).Return([]reportdb.ListItemHistoryRow{
			{
				ID:            "trans-1",
				ItemCode:      &itemCode,
				Type:          reportdb.InventoryTransTypeADJUSTIN,
				Quantity:      decimal.NewFromInt(4),
				TransactionID: "tx-1",
				CreatedAt:     now,
			},
		}, nil)
		// act
		out, total, err := s.sut.ItemHistory(ctx, domain.Filter{OrgID: "org-1", ItemCode: &itemCode, Limit: 20})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "trans-1", out[0].ID)
		assert.Equal(t, "ADJUST_IN", out[0].Type)
	})
}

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
)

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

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

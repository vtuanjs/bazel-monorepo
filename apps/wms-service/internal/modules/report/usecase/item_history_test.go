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

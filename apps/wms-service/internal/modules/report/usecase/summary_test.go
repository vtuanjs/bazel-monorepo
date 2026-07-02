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

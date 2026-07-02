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

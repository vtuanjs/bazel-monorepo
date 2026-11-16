package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	mock_adjust_request_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/mock"
)

func TestQuery_GetAdjustRequest(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_adjust_request_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_adjust_request_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("return error when header lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetAdjustRequestByID(gomock.Any(), gomock.Any(), adjustdb.GetAdjustRequestByIDParams{ID: "ar-1", OrgID: "org-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetAdjustRequest(ctx, "ar-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when header missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetAdjustRequestByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetAdjustRequest(ctx, "missing", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when items lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "ADJ/001"
		s.mockRepo.EXPECT().GetAdjustRequestByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&adjustdb.AdjustRequest{ID: "ar-1", OrgID: "org-1", Code: &code}, nil)
		s.mockRepo.EXPECT().ListAdjustRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetAdjustRequest(ctx, "ar-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return output with items when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "ADJ/001"
		s.mockRepo.EXPECT().GetAdjustRequestByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&adjustdb.AdjustRequest{ID: "ar-1", OrgID: "org-1", Code: &code}, nil)
		items := []adjustdb.AdjustRequestItem{
			{ID: "item-1", OrgID: "org-1", AdjustRequestID: "ar-1", Seq: 1, Code: "SKU-1", AdjustType: adjustdb.InventoryTransTypeADJUSTIN, AdjustQuantity: decimal.NewFromInt(5), Reason: adjustdb.AdjustReasonOTHER, InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().ListAdjustRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(items, nil)
		// act
		out, err := s.sut.GetAdjustRequest(ctx, "ar-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "ar-1", out.ID)
		assert.Equal(t, "ADJ/001", out.Code)
		assert.Len(t, out.Items, 1)
		assert.Equal(t, "SKU-1", out.Items[0].Code)
	})
}

func TestQuery_ListAdjustRequests(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_adjust_request_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_adjust_request_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.ListAdjustRequestsInput{OrgID: "org-1", Limit: 10, Offset: 0}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		out, total, err := s.sut.ListAdjustRequests(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.ListAdjustRequests(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when items lookup fails for a row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "ADJ/001"
		s.mockRepo.EXPECT().CountAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]adjustdb.AdjustRequest{{ID: "ar-1", OrgID: "org-1", Code: &code}}, nil)
		s.mockRepo.EXPECT().ListAdjustRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.ListAdjustRequests(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return paginated output with items when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "ADJ/001"
		s.mockRepo.EXPECT().CountAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListAdjustRequests(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]adjustdb.AdjustRequest{{ID: "ar-1", OrgID: "org-1", Code: &code}}, nil)
		items := []adjustdb.AdjustRequestItem{
			{ID: "item-1", OrgID: "org-1", AdjustRequestID: "ar-1", Seq: 1, Code: "SKU-1", AdjustType: adjustdb.InventoryTransTypeADJUSTOUT, AdjustQuantity: decimal.NewFromInt(2), Reason: adjustdb.AdjustReasonLIQUIDATION, InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().ListAdjustRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(items, nil)
		// act
		out, total, err := s.sut.ListAdjustRequests(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "ar-1", out[0].ID)
		assert.Len(t, out[0].Items, 1)
	})
}

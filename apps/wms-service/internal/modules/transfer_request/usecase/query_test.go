package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	mock_transfer_request_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/mock"
)

func TestQuery_GetTransferRequest(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_transfer_request_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_transfer_request_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("return error when header lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetTransferRequestByID(gomock.Any(), gomock.Any(), transferdb.GetTransferRequestByIDParams{ID: "tr-1", OrgID: "org-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetTransferRequest(ctx, "tr-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when header missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetTransferRequestByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetTransferRequest(ctx, "missing", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when items lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		s.mockRepo.EXPECT().GetTransferRequestByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&transferdb.TransferRequest{ID: "tr-1", OrgID: "org-1", Code: &code}, nil)
		s.mockRepo.EXPECT().ListTransferRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetTransferRequest(ctx, "tr-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return output with items when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		itemCode := "SKU-1"
		qty := decimal.NewFromInt(5)
		s.mockRepo.EXPECT().GetTransferRequestByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&transferdb.TransferRequest{ID: "tr-1", OrgID: "org-1", Code: &code}, nil)
		items := []transferdb.TransferRequestItem{
			{ID: "item-1", OrgID: "org-1", TransferRequestID: "tr-1", Seq: 1, ItemCode: &itemCode, Quantity: &qty, InventoryID: strPtr("inv-1")},
		}
		s.mockRepo.EXPECT().ListTransferRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(items, nil)
		// act
		out, err := s.sut.GetTransferRequest(ctx, "tr-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "tr-1", out.ID)
		assert.Equal(t, "TRF/001", out.Code)
		assert.Len(t, out.Items, 1)
		assert.Equal(t, "SKU-1", out.Items[0].ItemCode)
	})
}

func TestQuery_ListTransferRequests(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_transfer_request_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_transfer_request_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.ListTransferRequestsInput{OrgID: "org-1", Limit: 10, Offset: 0}

	t.Run("return error when count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		out, total, err := s.sut.ListTransferRequests(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().CountTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.ListTransferRequests(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when items lookup fails for a row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		s.mockRepo.EXPECT().CountTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]transferdb.TransferRequest{{ID: "tr-1", OrgID: "org-1", Code: &code}}, nil)
		s.mockRepo.EXPECT().ListTransferRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, total, err := s.sut.ListTransferRequests(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return paginated output with items when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		s.mockRepo.EXPECT().CountTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockRepo.EXPECT().ListTransferRequests(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]transferdb.TransferRequest{{ID: "tr-1", OrgID: "org-1", Code: &code}}, nil)
		itemCode := "SKU-1"
		qty := decimal.NewFromInt(2)
		items := []transferdb.TransferRequestItem{
			{ID: "item-1", OrgID: "org-1", TransferRequestID: "tr-1", Seq: 1, ItemCode: &itemCode, Quantity: &qty, InventoryID: strPtr("inv-1")},
		}
		s.mockRepo.EXPECT().ListTransferRequestItemsByParent(gomock.Any(), gomock.Any(), gomock.Any()).Return(items, nil)
		// act
		out, total, err := s.sut.ListTransferRequests(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "tr-1", out[0].ID)
		assert.Len(t, out[0].Items, 1)
	})
}

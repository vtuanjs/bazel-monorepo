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
	mock_transfer_request_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain/mock"
	mock_transfer_request_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/usecase/mock"
	inventorydomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_CreateTransferRequest(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")
	// Carry a stub tx so CreateTransferRequest's transaction.WithTx runs its
	// callback inline (the command's db pool is nil in unit tests).
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut         *command
		mockRepo    *mock_transfer_request_domain.MockTransferRequestRepository
		mockCounter *mock_transfer_request_usecase.MockCounterUsecase
		mockInv     *mock_transfer_request_usecase.MockInventoryCommand
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_transfer_request_domain.NewMockTransferRequestRepository(ctrl)
		mockCounter := mock_transfer_request_usecase.NewMockCounterUsecase(ctrl)
		mockInv := mock_transfer_request_usecase.NewMockInventoryCommand(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter, inventory: mockInv},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
			mockInv:     mockInv,
		}
	}

	qty := decimal.NewFromInt(5)
	oneItemInput := domain.CreateTransferRequestInput{
		OrgID: "org-1",
		Items: []domain.CreateTransferRequestItemInput{
			{
				ItemCode:     strPtr("SKU-1"),
				Quantity:     &qty,
				FromLocation: []byte(`{"id":"loc-a","code":"A"}`),
				ToLocation:   []byte(`{"id":"loc-b","code":"B"}`),
				InventoryID:  "inv-1",
			},
		},
	}

	t.Run("return error when counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "TRF").Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateTransferRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when header insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "TRF").Return("TRF/001", nil)
		s.mockRepo.EXPECT().InsertTransferRequest(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateTransferRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when item insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "TRF").Return("TRF/001", nil)
		code := "TRF/001"
		s.mockRepo.EXPECT().InsertTransferRequest(gomock.Any(), gomock.Any()).Return(&domain.TransferRequest{ID: "tr-1", OrgID: "org-1", Code: &code}, nil)
		s.mockRepo.EXPECT().InsertTransferRequestItems(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateTransferRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when transfer-out ledger post fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "TRF").Return("TRF/001", nil)
		s.mockRepo.EXPECT().InsertTransferRequest(gomock.Any(), gomock.Any()).Return(&domain.TransferRequest{ID: "tr-1", OrgID: "org-1", Code: &code}, nil)
		savedItems := []domain.TransferRequestItem{
			{ID: "item-1", OrgID: "org-1", TransferRequestID: "tr-1", Seq: 1, Quantity: &qty, FromLocation: []byte(`{"id":"loc-a","code":"A"}`), ToLocation: []byte(`{"id":"loc-b","code":"B"}`), InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().InsertTransferRequestItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).Return(nil, errors.New("ledger down"))
		// act
		out, err := s.sut.CreateTransferRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when transfer-in ledger post fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "TRF").Return("TRF/001", nil)
		s.mockRepo.EXPECT().InsertTransferRequest(gomock.Any(), gomock.Any()).Return(&domain.TransferRequest{ID: "tr-1", OrgID: "org-1", Code: &code}, nil)
		savedItems := []domain.TransferRequestItem{
			{ID: "item-1", OrgID: "org-1", TransferRequestID: "tr-1", Seq: 1, Quantity: &qty, FromLocation: []byte(`{"id":"loc-a","code":"A"}`), ToLocation: []byte(`{"id":"loc-b","code":"B"}`), InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().InsertTransferRequestItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		gomock.InOrder(
			s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, in inventorydomain.CreateInventoryTransInput) (*inventorydomain.InventoryTrans, error) {
					assert.Equal(t, inventorydomain.TransTransferOut, in.Type)
					assert.Equal(t, "loc-a", in.LocationID)
					return &inventorydomain.InventoryTrans{ID: "trans-out"}, nil
				},
			),
			s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).Return(nil, errs.NewValidationError("SOME_ERROR", "boom", nil)),
		)
		// act
		out, err := s.sut.CreateTransferRequest(ctx, oneItemInput)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeValidationError))
		assert.Nil(t, out)
	})

	t.Run("return output and post transfer-out then transfer-in per item when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "TRF/001"
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "TRF").Return("TRF/001", nil)
		s.mockRepo.EXPECT().InsertTransferRequest(gomock.Any(), gomock.Any()).Return(&domain.TransferRequest{ID: "tr-1", OrgID: "org-1", Code: &code}, nil)
		itemCode := "SKU-1"
		savedItems := []domain.TransferRequestItem{
			{ID: "item-1", OrgID: "org-1", TransferRequestID: "tr-1", Seq: 1, ItemCode: &itemCode, Quantity: &qty, FromLocation: []byte(`{"id":"loc-a","code":"A"}`), ToLocation: []byte(`{"id":"loc-b","code":"B"}`), InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().InsertTransferRequestItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		gomock.InOrder(
			s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, in inventorydomain.CreateInventoryTransInput) (*inventorydomain.InventoryTrans, error) {
					assert.Equal(t, "inv-1", in.InventoryID)
					assert.Equal(t, inventorydomain.TransTransferOut, in.Type)
					assert.Equal(t, "loc-a", in.LocationID)
					assert.Equal(t, "A", in.LocationCode)
					return &inventorydomain.InventoryTrans{ID: "trans-out"}, nil
				},
			),
			s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, in inventorydomain.CreateInventoryTransInput) (*inventorydomain.InventoryTrans, error) {
					assert.Equal(t, "inv-1", in.InventoryID)
					assert.Equal(t, inventorydomain.TransTransferIn, in.Type)
					assert.Equal(t, "loc-b", in.LocationID)
					assert.Equal(t, "B", in.LocationCode)
					return &inventorydomain.InventoryTrans{ID: "trans-in"}, nil
				},
			),
		)
		// act
		out, err := s.sut.CreateTransferRequest(ctx, oneItemInput)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "tr-1", out.ID)
		assert.Equal(t, "TRF/001", out.Code)
		assert.Len(t, out.Items, 1)
		assert.Equal(t, "SKU-1", out.Items[0].ItemCode)
	})
}

func strPtr(s string) *string { return &s }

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
	mock_adjust_request_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain/mock"
	mock_adjust_request_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/usecase/mock"
	inventorydomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_CreateAdjustRequest(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")
	// Carry a stub tx so CreateAdjustRequest's transaction.WithTx runs its
	// callback inline (the command's db pool is nil in unit tests).
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut          *command
		mockRepo     *mock_adjust_request_domain.MockAdjustRequestRepository
		mockCounter  *mock_adjust_request_usecase.MockCounterUsecase
		mockInv      *mock_adjust_request_usecase.MockInventoryCommand
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_adjust_request_domain.NewMockAdjustRequestRepository(ctrl)
		mockCounter := mock_adjust_request_usecase.NewMockCounterUsecase(ctrl)
		mockInv := mock_adjust_request_usecase.NewMockInventoryCommand(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter, inventory: mockInv},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
			mockInv:     mockInv,
		}
	}

	oneItemInput := domain.CreateAdjustRequestInput{
		OrgID: "org-1",
		Items: []domain.CreateAdjustRequestItemInput{
			{
				Code:           "SKU-1",
				AdjustType:     domain.AdjustTypeIn,
				AdjustQuantity: decimal.NewFromInt(5),
				Reason:         domain.ReasonOther,
				InventoryID:    "inv-1",
			},
		},
	}

	t.Run("return error when counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "ADJ").Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateAdjustRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when header insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "ADJ").Return("ADJ/001", nil)
		s.mockRepo.EXPECT().InsertAdjustRequest(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateAdjustRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when item insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "ADJ").Return("ADJ/001", nil)
		code := "ADJ/001"
		s.mockRepo.EXPECT().InsertAdjustRequest(gomock.Any(), gomock.Any()).Return(&domain.AdjustRequest{ID: "ar-1", OrgID: "org-1", Code: &code}, nil)
		s.mockRepo.EXPECT().InsertAdjustRequestItems(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateAdjustRequest(ctx, oneItemInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when ledger post fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "ADJ/001"
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "ADJ").Return("ADJ/001", nil)
		s.mockRepo.EXPECT().InsertAdjustRequest(gomock.Any(), gomock.Any()).Return(&domain.AdjustRequest{ID: "ar-1", OrgID: "org-1", Code: &code}, nil)
		savedItems := []domain.AdjustRequestItem{
			{ID: "item-1", OrgID: "org-1", AdjustRequestID: "ar-1", Seq: 1, Code: "SKU-1", AdjustType: domain.AdjustTypeIn, AdjustQuantity: decimal.NewFromInt(5), InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().InsertAdjustRequestItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).Return(nil, errs.NewValidationError("INVENTORY_BALANCE_NEGATIVE", "resulting inventory balance cannot be negative", nil))
		// act
		out, err := s.sut.CreateAdjustRequest(ctx, oneItemInput)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeValidationError))
		assert.Nil(t, out)
	})

	t.Run("return output and post one ledger entry per item when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		code := "ADJ/001"
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "ADJ").Return("ADJ/001", nil)
		s.mockRepo.EXPECT().InsertAdjustRequest(gomock.Any(), gomock.Any()).Return(&domain.AdjustRequest{ID: "ar-1", OrgID: "org-1", Code: &code}, nil)
		savedItems := []domain.AdjustRequestItem{
			{ID: "item-1", OrgID: "org-1", AdjustRequestID: "ar-1", Seq: 1, Code: "SKU-1", AdjustType: domain.AdjustTypeIn, AdjustQuantity: decimal.NewFromInt(5), InventoryID: "inv-1"},
		}
		s.mockRepo.EXPECT().InsertAdjustRequestItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		s.mockInv.EXPECT().IncreaseInventory(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, in inventorydomain.CreateInventoryTransInput) (*inventorydomain.InventoryTrans, error) {
				assert.Equal(t, "inv-1", in.InventoryID)
				assert.Equal(t, inventorydomain.TransAdjustIn, in.Type)
				return &inventorydomain.InventoryTrans{ID: "trans-1"}, nil
			},
		)
		// act
		out, err := s.sut.CreateAdjustRequest(ctx, oneItemInput)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "ar-1", out.ID)
		assert.Equal(t, "ADJ/001", out.Code)
		assert.Len(t, out.Items, 1)
		assert.Equal(t, "SKU-1", out.Items[0].Code)
	})
}

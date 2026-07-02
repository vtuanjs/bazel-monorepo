package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	mock_outbound_order_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain/mock"
	mock_outbound_order_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_CreateFromBatchOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut         *command
		mockRepo    *mock_outbound_order_domain.MockOutboundOrderRepository
		mockCounter *mock_outbound_order_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_outbound_order_domain.NewMockOutboundOrderRepository(ctrl)
		mockCounter := mock_outbound_order_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
		}
	}

	batchID := "batch-1"
	in := domain.CreateOutboundOrderInput{
		OrgID:         "org-1",
		WarehouseCode: "WH-1",
		BatchOrderID:  &batchID,
	}

	t.Run("return error when delegated create fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateFromBatchOrder(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return output with batch_order_id when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("OUT/001", nil)
		s.mockRepo.EXPECT().InsertOutboundOrder(gomock.Any(), gomock.Any()).Return(&domain.OutboundOrder{ID: "oo-1", OrgID: "org-1", Code: "OUT/001", BatchOrderID: &batchID}, nil)
		s.mockRepo.EXPECT().InsertOutboundOrderItems(gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.CreateFromBatchOrder(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, batchID, out.BatchOrderID)
	})
}

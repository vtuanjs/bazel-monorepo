package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	mock_attachments_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain/mock"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	mock_inbound_order_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain/mock"
	mock_inbound_order_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_CreateInboundOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")
	// Carry a stub tx so CreateInboundOrder's transaction.WithTx runs its
	// callback inline (the command's db pool is nil in unit tests).
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut         *command
		mockRepo    *mock_inbound_order_domain.MockInboundOrderRepository
		mockCounter *mock_inbound_order_usecase.MockCounterUsecase
		mockAttach  *mock_attachments_domain.MockAttachmentRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_domain.NewMockInboundOrderRepository(ctrl)
		mockCounter := mock_inbound_order_usecase.NewMockCounterUsecase(ctrl)
		mockAttach := mock_attachments_domain.NewMockAttachmentRepository(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter, attachmentRepo: mockAttach},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
			mockAttach:  mockAttach,
		}
	}

	basicInput := domain.CreateInboundOrderInput{
		OrgID:         "org-1",
		WarehouseCode: "WH-1",
		Items: []domain.CreateInboundOrderItemInput{
			{Code: strPtrTest("SKU-1")},
		},
	}

	t.Run("return error when counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "INB").Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateInboundOrder(ctx, basicInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when header insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "INB").Return("INB/001", nil)
		s.mockRepo.EXPECT().InsertInboundOrder(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateInboundOrder(ctx, basicInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when item insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "INB").Return("INB/001", nil)
		s.mockRepo.EXPECT().InsertInboundOrder(gomock.Any(), gomock.Any()).Return(&domain.InboundOrder{ID: "io-1", OrgID: "org-1", Code: "INB/001"}, nil)
		s.mockRepo.EXPECT().InsertInboundOrderItems(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateInboundOrder(ctx, basicInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when attachment link fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := basicInput
		in.Attachments = []domain.AttachmentItemInput{{URL: "https://x/a.pdf", Name: "a.pdf"}}
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "INB").Return("INB/001", nil)
		s.mockRepo.EXPECT().InsertInboundOrder(gomock.Any(), gomock.Any()).Return(&domain.InboundOrder{ID: "io-1", OrgID: "org-1", Code: "INB/001"}, nil)
		s.mockRepo.EXPECT().InsertInboundOrderItems(gomock.Any(), gomock.Any()).Return([]domain.InboundOrderItem{{ID: "item-1", OrgID: "org-1", InboundOrderID: "io-1", Seq: 1}}, nil)
		s.mockAttach.EXPECT().ReplaceAttachments(gomock.Any(), gomock.Any(), "org-1", "io-1", "INBOUND_ORDER", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateInboundOrder(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return output when create succeeds without attachments", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "INB").Return("INB/001", nil)
		s.mockRepo.EXPECT().InsertInboundOrder(gomock.Any(), gomock.Any()).Return(&domain.InboundOrder{ID: "io-1", OrgID: "org-1", Code: "INB/001", WMSStatus: domain.InboundStatusNew}, nil)
		savedItems := []domain.InboundOrderItem{
			{ID: "item-1", OrgID: "org-1", InboundOrderID: "io-1", Seq: 1, Code: strPtrTest("SKU-1")},
		}
		s.mockRepo.EXPECT().InsertInboundOrderItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		// act
		out, err := s.sut.CreateInboundOrder(ctx, basicInput)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "io-1", out.ID)
		assert.Equal(t, "INB/001", out.Code)
		assert.Equal(t, string(domain.InboundStatusNew), out.WMSStatus)
	})

	t.Run("return output and link attachments when create succeeds with attachments", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := basicInput
		in.Attachments = []domain.AttachmentItemInput{{URL: "https://x/a.pdf", Name: "a.pdf"}}
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "INB").Return("INB/001", nil)
		s.mockRepo.EXPECT().InsertInboundOrder(gomock.Any(), gomock.Any()).Return(&domain.InboundOrder{ID: "io-1", OrgID: "org-1", Code: "INB/001"}, nil)
		s.mockRepo.EXPECT().InsertInboundOrderItems(gomock.Any(), gomock.Any()).Return([]domain.InboundOrderItem{{ID: "item-1", OrgID: "org-1", InboundOrderID: "io-1", Seq: 1}}, nil)
		s.mockAttach.EXPECT().ReplaceAttachments(gomock.Any(), gomock.Any(), "org-1", "io-1", "INBOUND_ORDER", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ database.DB, orgID, refID, refType string, _ []attachmentsdomain.AttachmentInput) ([]attachmentsdomain.Attachment, error) {
				assert.Equal(t, "org-1", orgID)
				assert.Equal(t, "io-1", refID)
				assert.Equal(t, "INBOUND_ORDER", refType)
				return nil, nil
			})
		// act
		out, err := s.sut.CreateInboundOrder(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
	})
}

func strPtrTest(s string) *string { return &s }

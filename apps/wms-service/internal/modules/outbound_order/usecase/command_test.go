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
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	mock_outbound_order_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain/mock"
	mock_outbound_order_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_CreateOutboundOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")
	// Carry a stub tx so CreateOutboundOrder's transaction.WithTx runs its
	// callback inline (the command's db pool is nil in unit tests).
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut         *command
		mockRepo    *mock_outbound_order_domain.MockOutboundOrderRepository
		mockCounter *mock_outbound_order_usecase.MockCounterUsecase
		mockAttach  *mock_attachments_domain.MockAttachmentRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_outbound_order_domain.NewMockOutboundOrderRepository(ctrl)
		mockCounter := mock_outbound_order_usecase.NewMockCounterUsecase(ctrl)
		mockAttach := mock_attachments_domain.NewMockAttachmentRepository(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter, attachmentRepo: mockAttach},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
			mockAttach:  mockAttach,
		}
	}

	basicInput := domain.CreateOutboundOrderInput{
		OrgID:         "org-1",
		WarehouseCode: "WH-1",
		Items: []domain.CreateOutboundOrderItemInput{
			{Code: strPtrTest("SKU-1")},
		},
	}

	t.Run("return error when counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateOutboundOrder(ctx, basicInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when header insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("OUT/001", nil)
		s.mockRepo.EXPECT().InsertOutboundOrder(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOutboundOrder(ctx, basicInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when item insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("OUT/001", nil)
		s.mockRepo.EXPECT().InsertOutboundOrder(gomock.Any(), gomock.Any()).Return(&domain.OutboundOrder{ID: "oo-1", OrgID: "org-1", Code: "OUT/001"}, nil)
		s.mockRepo.EXPECT().InsertOutboundOrderItems(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOutboundOrder(ctx, basicInput)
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
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("OUT/001", nil)
		s.mockRepo.EXPECT().InsertOutboundOrder(gomock.Any(), gomock.Any()).Return(&domain.OutboundOrder{ID: "oo-1", OrgID: "org-1", Code: "OUT/001"}, nil)
		s.mockRepo.EXPECT().InsertOutboundOrderItems(gomock.Any(), gomock.Any()).Return([]domain.OutboundOrderItem{{ID: "item-1", OrgID: "org-1", OutboundOrderID: "oo-1", Seq: 1}}, nil)
		s.mockAttach.EXPECT().ReplaceAttachments(gomock.Any(), gomock.Any(), "org-1", "oo-1", "OUTBOUND_ORDER", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOutboundOrder(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return output when create succeeds without attachments", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("OUT/001", nil)
		s.mockRepo.EXPECT().InsertOutboundOrder(gomock.Any(), gomock.Any()).Return(&domain.OutboundOrder{ID: "oo-1", OrgID: "org-1", Code: "OUT/001", WMSStatus: domain.OutboundStatusNew}, nil)
		savedItems := []domain.OutboundOrderItem{
			{ID: "item-1", OrgID: "org-1", OutboundOrderID: "oo-1", Seq: 1, Code: strPtrTest("SKU-1")},
		}
		s.mockRepo.EXPECT().InsertOutboundOrderItems(gomock.Any(), gomock.Any()).Return(savedItems, nil)
		// act
		out, err := s.sut.CreateOutboundOrder(ctx, basicInput)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "oo-1", out.ID)
		assert.Equal(t, "OUT/001", out.Code)
		assert.Equal(t, string(domain.OutboundStatusNew), out.WMSStatus)
	})

	t.Run("return output and link attachments when create succeeds with attachments", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := basicInput
		in.Attachments = []domain.AttachmentItemInput{{URL: "https://x/a.pdf", Name: "a.pdf"}}
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", "OUT").Return("OUT/001", nil)
		s.mockRepo.EXPECT().InsertOutboundOrder(gomock.Any(), gomock.Any()).Return(&domain.OutboundOrder{ID: "oo-1", OrgID: "org-1", Code: "OUT/001"}, nil)
		s.mockRepo.EXPECT().InsertOutboundOrderItems(gomock.Any(), gomock.Any()).Return([]domain.OutboundOrderItem{{ID: "item-1", OrgID: "org-1", OutboundOrderID: "oo-1", Seq: 1}}, nil)
		s.mockAttach.EXPECT().ReplaceAttachments(gomock.Any(), gomock.Any(), "org-1", "oo-1", "OUTBOUND_ORDER", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ database.DB, orgID, refID, refType string, _ []attachmentsdomain.AttachmentInput) ([]attachmentsdomain.Attachment, error) {
				assert.Equal(t, "org-1", orgID)
				assert.Equal(t, "oo-1", refID)
				assert.Equal(t, "OUTBOUND_ORDER", refType)
				return nil, nil
			})
		// act
		out, err := s.sut.CreateOutboundOrder(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
	})
}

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

func TestCommand_AcceptOutboundOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_outbound_order_domain.MockOutboundOrderRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_outbound_order_domain.NewMockOutboundOrderRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.AcceptOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return conflict error when version is stale", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
				o := &domain.OutboundOrder{ID: "oo-1", WMSStatus: domain.OutboundStatusNew, Version: 2}
				err := mutateFn(o)
				return nil, err
			},
		)
		// act
		out, err := s.sut.AcceptOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeConflictError))
		assert.Nil(t, out)
	})

	t.Run("return validation error when status is not NEW", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
				o := &domain.OutboundOrder{ID: "oo-1", WMSStatus: domain.OutboundStatusAccepted, Version: 1}
				err := mutateFn(o)
				return nil, err
			},
		)
		// act
		out, err := s.sut.AcceptOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeValidationError))
		assert.Nil(t, out)
	})

	t.Run("return output when accept succeeds from NEW", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
				o := &domain.OutboundOrder{ID: "oo-1", WMSStatus: domain.OutboundStatusNew, Version: 1}
				if err := mutateFn(o); err != nil {
					return nil, err
				}
				o.Version++
				return o, nil
			},
		)
		// act
		out, err := s.sut.AcceptOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, string(domain.OutboundStatusAccepted), out.WMSStatus)
	})
}

func TestCommand_CancelOutboundOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_outbound_order_domain.MockOutboundOrderRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_outbound_order_domain.NewMockOutboundOrderRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CancelOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return conflict error when version is stale", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
				o := &domain.OutboundOrder{ID: "oo-1", WMSStatus: domain.OutboundStatusNew, Version: 2}
				err := mutateFn(o)
				return nil, err
			},
		)
		// act
		out, err := s.sut.CancelOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeConflictError))
		assert.Nil(t, out)
	})

	t.Run("return validation error when status is terminal", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
				o := &domain.OutboundOrder{ID: "oo-1", WMSStatus: domain.OutboundStatusCompleted, Version: 1}
				err := mutateFn(o)
				return nil, err
			},
		)
		// act
		out, err := s.sut.CancelOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeValidationError))
		assert.Nil(t, out)
	})

	t.Run("return output when cancel succeeds from ACCEPTED", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateOutboundOrder(ctx, "oo-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
				o := &domain.OutboundOrder{ID: "oo-1", WMSStatus: domain.OutboundStatusAccepted, Version: 1}
				if err := mutateFn(o); err != nil {
					return nil, err
				}
				o.Version++
				return o, nil
			},
		)
		// act
		out, err := s.sut.CancelOutboundOrder(ctx, "oo-1", "org-1", 1)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, string(domain.OutboundStatusCancelled), out.WMSStatus)
	})
}

func strPtrTest(s string) *string { return &s }

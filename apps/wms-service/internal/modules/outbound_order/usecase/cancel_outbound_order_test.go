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
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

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

package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	mock_inbound_order_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_CancelInboundOrder(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_inbound_order_domain.MockInboundOrderRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_inbound_order_domain.NewMockInboundOrderRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateInboundOrder(ctx, "io-1", "org-1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CancelInboundOrder(ctx, "io-1", "org-1", 1)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return conflict error when version is stale", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateInboundOrder(ctx, "io-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.InboundOrder) error) (*domain.InboundOrder, error) {
				o := &domain.InboundOrder{ID: "io-1", WMSStatus: domain.InboundStatusNew, Version: 2}
				return nil, mutateFn(o)
			},
		)
		// act
		out, err := s.sut.CancelInboundOrder(ctx, "io-1", "org-1", 1)
		// assert
		assert.True(t, errs.IsCode(err, errs.CodeConflictError))
		assert.Nil(t, out)
	})

	for _, status := range []domain.EInboundStatus{domain.InboundStatusCompleted, domain.InboundStatusCancelled} {
		status := status
		t.Run("return validation error when status is "+string(status), func(t *testing.T) {
			ctrl := gomock.NewController(t)
			s := newSuite(ctrl)
			// arrange
			s.mockRepo.EXPECT().RetryUpdateInboundOrder(ctx, "io-1", "org-1", gomock.Any()).DoAndReturn(
				func(_ context.Context, _, _ string, mutateFn func(*domain.InboundOrder) error) (*domain.InboundOrder, error) {
					o := &domain.InboundOrder{ID: "io-1", WMSStatus: status, Version: 1}
					return nil, mutateFn(o)
				},
			)
			// act
			out, err := s.sut.CancelInboundOrder(ctx, "io-1", "org-1", 1)
			// assert
			assert.True(t, errs.IsCode(err, errs.CodeValidationError))
			assert.Nil(t, out)
		})
	}

	for _, status := range []domain.EInboundStatus{domain.InboundStatusNew, domain.InboundStatusAccepted} {
		status := status
		t.Run("return output when cancel succeeds from "+string(status), func(t *testing.T) {
			ctrl := gomock.NewController(t)
			s := newSuite(ctrl)
			// arrange
			s.mockRepo.EXPECT().RetryUpdateInboundOrder(ctx, "io-1", "org-1", gomock.Any()).DoAndReturn(
				func(_ context.Context, _, _ string, mutateFn func(*domain.InboundOrder) error) (*domain.InboundOrder, error) {
					o := &domain.InboundOrder{ID: "io-1", WMSStatus: status, Version: 1}
					if err := mutateFn(o); err != nil {
						return nil, err
					}
					o.Version++
					return o, nil
				},
			)
			// act
			out, err := s.sut.CancelInboundOrder(ctx, "io-1", "org-1", 1)
			// assert
			assert.NoError(t, err)
			assert.NotNil(t, out)
			assert.Equal(t, string(domain.InboundStatusCancelled), out.WMSStatus)
		})
	}
}

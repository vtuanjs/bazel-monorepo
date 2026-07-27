package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	mock_driver_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestCommand_DeleteDriver(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_driver_domain.MockDriverRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
	}

	in := domain.DeleteDriverInput{ID: "drv-1", OrgID: "org-1", Version: 1}

	t.Run("return error when the repository fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		err := s.sut.DeleteDriver(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("set deleted_at and the actor when the delete succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := &domain.Driver{ID: "drv-1", OrgID: "org-1", Phone: "0900000001"}
				if err := fn(d); err != nil {
					return nil, err
				}
				mutated = d
				return d, nil
			})
		// act
		err := s.sut.DeleteDriver(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, mutated.DeletedAt)
		assert.WithinDuration(t, time.Now().UTC(), *mutated.DeletedAt, time.Minute)
		assert.Equal(t, "actor-1", *mutated.UpdatedByID)
	})

	// The partial unique indexes free the phone number on soft delete, so the
	// usecase does not blank it out the way the legacy service did.
	t.Run("leave the phone number in place on soft delete", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := &domain.Driver{ID: "drv-1", OrgID: "org-1", Phone: "0900000001"}
				_ = fn(d)
				mutated = d
				return d, nil
			})
		// act
		err := s.sut.DeleteDriver(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "0900000001", mutated.Phone)
	})
}

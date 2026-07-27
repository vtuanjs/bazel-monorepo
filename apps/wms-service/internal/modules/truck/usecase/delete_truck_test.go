package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	mock_truck_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestCommand_DeleteTruck(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_truck_domain.MockTruckRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_truck_domain.NewMockTruckRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
	}

	input := domain.DeleteTruckInput{ID: "truck-1", OrgID: "org-1", Version: 1}

	t.Run("return error when the repository update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateTruck(gomock.Any(), "truck-1", "org-1", gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		err := s.sut.DeleteTruck(ctx, input)
		// assert
		assert.Error(t, err)
	})

	t.Run("mark the truck deleted and stamp the actor", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.Truck{ID: "truck-1", OrgID: "org-1", Status: domain.StatusActivated}
		s.mockRepo.EXPECT().RetryUpdateTruck(gomock.Any(), "truck-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.Truck) error) (*domain.Truck, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
		// act
		err := s.sut.DeleteTruck(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, loaded.DeletedAt)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
	})
}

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
	mock_truck_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_CreateTruck(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *command
		mockRepo    *mock_truck_domain.MockTruckRepository
		mockCounter *mock_truck_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_truck_domain.NewMockTruckRepository(ctrl)
		mockCounter := mock_truck_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
		}
	}

	validInput := domain.CreateTruckInput{
		OrgID: "org-1",
		General: domain.General{
			TruckPlate: "51C-123.45",
			TruckType:  domain.TypeDryBox,
		},
	}

	t.Run("return error when the plate is missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.CreateTruck(ctx, domain.CreateTruckInput{
			OrgID:   "org-1",
			General: domain.General{TruckType: domain.TypeDryBox},
		})
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the truck type is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.CreateTruck(ctx, domain.CreateTruckInput{
			OrgID:   "org-1",
			General: domain.General{TruckPlate: "51C-123.45", TruckType: domain.Type("SPACESHIP")},
		})
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the status is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput
		in.Status = domain.Status("SLEEPING")
		// act
		out, err := s.sut.CreateTruck(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the manufacture date is in the future", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		future := time.Now().Add(48 * time.Hour)
		in := validInput
		in.General.ManufactureDate = &future
		// act
		out, err := s.sut.CreateTruck(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the registration expiry date is in the past", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		past := time.Now().Add(-48 * time.Hour)
		in := validInput
		in.General.RegistrationExpiryDate = &past
		// act
		out, err := s.sut.CreateTruck(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", truckCounterName).Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateTruck(ctx, validInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when the insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", truckCounterName).Return("TRK/20260727/00001", nil)
		s.mockRepo.EXPECT().InsertTruck(gomock.Any(), gomock.Any()).Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.CreateTruck(ctx, validInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("default the status to ACTIVATED and stamp the actor from context", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", truckCounterName).Return("TRK/20260727/00001", nil)
		s.mockRepo.EXPECT().InsertTruck(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, tr *domain.Truck) (*domain.Truck, error) {
				assert.Equal(t, domain.StatusActivated, tr.Status)
				assert.Equal(t, "TRK/20260727/00001", tr.Code)
				assert.Equal(t, "actor-1", *tr.CreatedByID)
				assert.Equal(t, "actor-1", *tr.UpdatedByID)
				assert.NotEmpty(t, tr.ID)
				return tr, nil
			})
		// act
		out, err := s.sut.CreateTruck(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ACTIVATED", out.Status)
		assert.Equal(t, "51C-123.45", out.General.TruckPlate)
	})

	t.Run("keep an explicit DEACTIVATE status", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput
		in.Status = domain.StatusDeactivate
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", truckCounterName).Return("TRK/20260727/00002", nil)
		s.mockRepo.EXPECT().InsertTruck(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, tr *domain.Truck) (*domain.Truck, error) { return tr, nil })
		// act
		out, err := s.sut.CreateTruck(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "DEACTIVATE", out.Status)
	})
}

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
		sut         *Command
		mockRepo    *mock_truck_domain.MockTruckRepository
		mockCounter *mock_truck_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_truck_domain.NewMockTruckRepository(ctrl)
		mockCounter := mock_truck_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &Command{repo: mockRepo, counter: mockCounter},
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
				assert.WithinDuration(t, time.Now(), tr.UpdatedAt, time.Second)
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

func TestCommand_UpdateTruck(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_truck_domain.MockTruckRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_truck_domain.NewMockTruckRepository(ctrl)
		return &testSuite{sut: &Command{repo: mockRepo}, mockRepo: mockRepo}
	}

	validInput := domain.UpdateTruckInput{
		ID:    "truck-1",
		OrgID: "org-1",
		General: domain.General{
			TruckPlate: "51C-999.99",
			TruckType:  domain.TypeTractor,
		},
		Version: 1,
	}

	// runMutation makes the repo mock invoke the closure against `loaded`,
	// so the test can assert on the mutated aggregate.
	runMutation := func(s *testSuite, loaded *domain.Truck) {
		s.mockRepo.EXPECT().RetryUpdateTruck(gomock.Any(), "truck-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.Truck) error) (*domain.Truck, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
	}

	t.Run("return error when the plate is missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.UpdateTruck(ctx, domain.UpdateTruckInput{
			ID:      "truck-1",
			OrgID:   "org-1",
			General: domain.General{TruckType: domain.TypeTractor},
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
		in.Status = domain.Status("PARKED")
		// act
		out, err := s.sut.UpdateTruck(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the repository update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateTruck(gomock.Any(), "truck-1", "org-1", gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.UpdateTruck(ctx, validInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("accept an update that omits the optional dates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — legacy rejected this; every partial edit had to resend all
		// three dates.
		loaded := &domain.Truck{ID: "truck-1", OrgID: "org-1", Status: domain.StatusActivated}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateTruck(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "51C-999.99", out.General.TruckPlate)
	})

	t.Run("stamp the actor from context", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.Truck{ID: "truck-1", OrgID: "org-1", Status: domain.StatusActivated}
		runMutation(s, loaded)
		// act
		_, err := s.sut.UpdateTruck(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})

	t.Run("preserve the stored driver snapshot the request cannot set", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		stored := []byte(`{"_id":"drv-1","name":"Nam"}`)
		loaded := &domain.Truck{
			ID:      "truck-1",
			OrgID:   "org-1",
			Status:  domain.StatusActivated,
			General: domain.General{Driver: &stored},
		}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateTruck(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, stored, out.General.Driver)
	})

	t.Run("keep the stored status when the request omits it", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.Truck{ID: "truck-1", OrgID: "org-1", Status: domain.StatusDeactivate}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateTruck(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "DEACTIVATE", out.Status)
	})

	t.Run("apply the requested status when it is supplied", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput
		in.Status = domain.StatusDeactivate
		loaded := &domain.Truck{ID: "truck-1", OrgID: "org-1", Status: domain.StatusActivated}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateTruck(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "DEACTIVATE", out.Status)
	})

	t.Run("replace the specification and additional blocks", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		tons := 12.5
		party := "Wareflex Logistics"
		in := validInput
		in.Specification = domain.Specification{CapacityByTon: &tons}
		in.Additional = domain.Additional{OperationParty: &party}
		loaded := &domain.Truck{ID: "truck-1", OrgID: "org-1", Status: domain.StatusActivated}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateTruck(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, 12.5, out.Specification.CapacityByTon)
		assert.Equal(t, "Wareflex Logistics", out.Additional.OperationParty)
	})
}

func TestCommand_DeleteTruck(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_truck_domain.MockTruckRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_truck_domain.NewMockTruckRepository(ctrl)
		return &testSuite{sut: &Command{repo: mockRepo}, mockRepo: mockRepo}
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
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})
}

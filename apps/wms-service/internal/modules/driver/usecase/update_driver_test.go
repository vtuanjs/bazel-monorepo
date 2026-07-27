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
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_UpdateDriver(t *testing.T) {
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

	validInput := func() domain.UpdateDriverInput {
		return domain.UpdateDriverInput{
			ID:                "drv-1",
			OrgID:             "org-1",
			Name:              "Nguyen Van B",
			Email:             "b@example.com",
			IDCardNo:          "079123456789",
			IDCardIssuedDate:  time.Now().UTC().AddDate(-2, 0, 0),
			IDCardIssuedPlace: "TP.HCM",
			LicenseNo:         "LIC-2",
			LicenseExpiryDate: time.Now().UTC().AddDate(2, 0, 0),
			Version:           1,
		}
	}

	// stored is the aggregate the repository hands to the mutate closure.
	stored := func() *domain.Driver {
		return &domain.Driver{
			ID:     "drv-1",
			OrgID:  "org-1",
			Code:   "DRV/20260727/00001",
			Phone:  "0900000001",
			Status: domain.StatusActivated,
		}
	}

	t.Run("return validation error when the status is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		bad := domain.Status("PAUSED")
		in.Status = &bad
		// act
		out, err := s.sut.UpdateDriver(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return validation error when the licence has already expired", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		in.LicenseExpiryDate = time.Now().UTC().AddDate(0, 0, -1)
		// act
		out, err := s.sut.UpdateDriver(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	// Legacy compared `undefined <= now` and threw on every partial payload;
	// here a zero date means "not supplied" and the guard is skipped.
	t.Run("accept a payload that omits both dates", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		in.IDCardIssuedDate = time.Time{}
		in.LicenseExpiryDate = time.Time{}
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := stored()
				return d, fn(d)
			})
		// act
		out, err := s.sut.UpdateDriver(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
	})

	t.Run("return error when the repository fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.UpdateDriver(ctx, validInput())
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("apply the editable fields and stamp the actor", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := stored()
				if err := fn(d); err != nil {
					return nil, err
				}
				mutated = d
				return d, nil
			})
		// act
		out, err := s.sut.UpdateDriver(ctx, validInput())
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Nguyen Van B", mutated.Name)
		assert.Equal(t, "b@example.com", mutated.Email)
		assert.Equal(t, "LIC-2", mutated.LicenseNo)
		assert.Equal(t, "actor-1", *mutated.UpdatedByID)
		assert.Equal(t, "Nguyen Van B", out.Name)
	})

	// The phone number is the driver's sign-in identity and is not editable.
	t.Run("leave the phone number untouched", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := stored()
				_ = fn(d)
				mutated = d
				return d, nil
			})
		// act
		_, err := s.sut.UpdateDriver(ctx, validInput())
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "0900000001", mutated.Phone)
	})

	t.Run("leave the status untouched when the payload omits it", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := stored()
				_ = fn(d)
				mutated = d
				return d, nil
			})
		// act
		_, err := s.sut.UpdateDriver(ctx, validInput())
		// assert
		assert.NoError(t, err)
		assert.Equal(t, domain.StatusActivated, mutated.Status)
	})

	t.Run("deactivate the driver when the payload carries a status", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		deactivate := domain.StatusDeactivate
		in.Status = &deactivate
		var mutated *domain.Driver
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := stored()
				_ = fn(d)
				mutated = d
				return d, nil
			})
		// act
		out, err := s.sut.UpdateDriver(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, domain.StatusDeactivate, mutated.Status)
		assert.Equal(t, "DEACTIVATE", out.Status)
	})
}

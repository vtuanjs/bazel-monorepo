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
	mock_driver_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_CreateDriver(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *Command
		mockRepo    *mock_driver_domain.MockDriverRepository
		mockCounter *mock_driver_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		mockCounter := mock_driver_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &Command{repo: mockRepo, counter: mockCounter},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
		}
	}

	validInput := func() domain.CreateDriverInput {
		return domain.CreateDriverInput{
			OrgID:             "org-1",
			Name:              "Nguyen Van A",
			Phone:             "0900000001",
			Email:             "a@example.com",
			IDCardNo:          "079123456789",
			IDCardIssuedDate:  time.Now().UTC().AddDate(-2, 0, 0),
			IDCardIssuedPlace: "TP.HCM",
			LicenseNo:         "LIC-1",
			LicenseExpiryDate: time.Now().UTC().AddDate(2, 0, 0),
		}
	}

	t.Run("return validation error when the licence class is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		bad := domain.LicenseType("Z9")
		in.LicenseType = &bad
		// act
		out, err := s.sut.CreateDriver(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return validation error when the bank is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		bad := domain.BankName("NOT_A_BANK")
		in.BankName = &bad
		// act
		out, err := s.sut.CreateDriver(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return validation error when the citizen id was issued in the future", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		in.IDCardIssuedDate = time.Now().UTC().AddDate(0, 0, 1)
		// act
		out, err := s.sut.CreateDriver(ctx, in)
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
		out, err := s.sut.CreateDriver(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", counterName).Return("", errors.New("counter down"))
		// act
		out, err := s.sut.CreateDriver(ctx, validInput())
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when the insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", counterName).Return("DRV/20260727/00001", nil)
		s.mockRepo.EXPECT().InsertDriver(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("DRIVER_PHONE_ALREADY_EXISTS", "dup", nil))
		// act
		out, err := s.sut.CreateDriver(ctx, validInput())
		// assert
		assert.True(t, errs.IsDuplicateError(err))
		assert.Nil(t, out)
	})

	t.Run("stamp the minted code, the actor and the ACTIVATED status when the create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", counterName).Return("DRV/20260727/00001", nil)
		s.mockRepo.EXPECT().InsertDriver(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, d *domain.Driver) (*domain.Driver, error) {
				assert.Equal(t, "DRV/20260727/00001", d.Code)
				assert.Equal(t, domain.StatusActivated, d.Status)
				assert.Equal(t, "actor-1", *d.CreatedByID)
				assert.Equal(t, "actor-1", *d.UpdatedByID)
				assert.WithinDuration(t, time.Now(), d.UpdatedAt, time.Second)
				assert.NotEmpty(t, d.ID)
				return d, nil
			})
		// act
		out, err := s.sut.CreateDriver(ctx, validInput())
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "DRV/20260727/00001", out.Code)
		assert.Equal(t, "ACTIVATED", out.Status)
	})

	t.Run("carry the optional user binding and address through to the aggregate", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		in := validInput()
		userID := "user-9"
		in.UserID = &userID
		in.Address = &domain.Address{Province: "TP.HCM", Street: "1 Nguyen Hue"}
		s.mockCounter.EXPECT().NextCode(ctx, "org-1", counterName).Return("DRV/20260727/00002", nil)
		s.mockRepo.EXPECT().InsertDriver(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, d *domain.Driver) (*domain.Driver, error) {
				assert.Equal(t, "user-9", *d.UserID)
				assert.Equal(t, "TP.HCM", d.Address.Province)
				return d, nil
			})
		// act
		out, err := s.sut.CreateDriver(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-9", out.UserID)
	})
}

func TestCommand_UpdateDriver(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_driver_domain.MockDriverRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		return &testSuite{sut: &Command{repo: mockRepo}, mockRepo: mockRepo}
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
		assert.WithinDuration(t, time.Now(), mutated.UpdatedAt, time.Second)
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

func TestCommand_MobileUpdateDriver(t *testing.T) {
	t.Parallel()
	base, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx := cserver.SetAuthClaims(base, "user-9", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_driver_domain.MockDriverRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		return &testSuite{sut: &Command{repo: mockRepo}, mockRepo: mockRepo}
	}

	stored := func() *domain.Driver {
		return &domain.Driver{
			ID:    "drv-1",
			OrgID: "org-1",
			Email: "old@example.com",
			Name:  "Nguyen Van A",
		}
	}

	t.Run("return unauthorized when the context carries no caller", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.MobileUpdateDriver(base, domain.MobileUpdateDriverInput{OrgID: "org-1"})
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
		assert.Nil(t, out)
	})

	t.Run("return not found when the caller has no driver record", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetDriverByUserID(gomock.Any(), "user-9", "org-1").
			Return(nil, errs.NewNotFoundError("DRIVER_NOT_FOUND", "driver not found", nil))
		// act
		out, err := s.sut.MobileUpdateDriver(ctx, domain.MobileUpdateDriverInput{OrgID: "org-1"})
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().GetDriverByUserID(gomock.Any(), "user-9", "org-1").Return(stored(), nil)
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.MobileUpdateDriver(ctx, domain.MobileUpdateDriverInput{OrgID: "org-1", Email: "new@example.com"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("update the e-mail and the avatar of the caller's own record", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().GetDriverByUserID(gomock.Any(), "user-9", "org-1").Return(stored(), nil)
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
		out, err := s.sut.MobileUpdateDriver(ctx, domain.MobileUpdateDriverInput{
			OrgID:  "org-1",
			Email:  "new@example.com",
			Avatar: &domain.Attachment{URL: "https://cdn/avatar.png", Name: "avatar.png"},
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "new@example.com", mutated.Email)
		assert.Equal(t, "https://cdn/avatar.png", mutated.Avatar.URL)
		assert.Equal(t, "user-9", *mutated.UpdatedByID)
		assert.WithinDuration(t, time.Now(), mutated.UpdatedAt, time.Second)
		assert.Equal(t, "new@example.com", out.Email)
	})

	// An omitted key never cleared a field in the legacy mobile payload.
	t.Run("leave the e-mail and avatar alone when the payload is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var mutated *domain.Driver
		s.mockRepo.EXPECT().GetDriverByUserID(gomock.Any(), "user-9", "org-1").Return(stored(), nil)
		s.mockRepo.EXPECT().RetryUpdateDriver(gomock.Any(), "drv-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, fn func(*domain.Driver) error) (*domain.Driver, error) {
				d := stored()
				_ = fn(d)
				mutated = d
				return d, nil
			})
		// act
		_, err := s.sut.MobileUpdateDriver(ctx, domain.MobileUpdateDriverInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "old@example.com", mutated.Email)
		assert.Nil(t, mutated.Avatar)
	})
}

func TestCommand_DeleteDriver(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_driver_domain.MockDriverRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		return &testSuite{sut: &Command{repo: mockRepo}, mockRepo: mockRepo}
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
		assert.WithinDuration(t, time.Now(), mutated.UpdatedAt, time.Second)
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

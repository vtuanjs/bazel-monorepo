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
		sut         *command
		mockRepo    *mock_driver_domain.MockDriverRepository
		mockCounter *mock_driver_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		mockCounter := mock_driver_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter},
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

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

func TestCommand_MobileUpdateDriver(t *testing.T) {
	t.Parallel()
	base, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx := cserver.SetAuthClaims(base, "user-9", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_driver_domain.MockDriverRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_driver_domain.NewMockDriverRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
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

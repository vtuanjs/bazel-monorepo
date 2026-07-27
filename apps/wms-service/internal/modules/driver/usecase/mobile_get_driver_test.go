package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	mock_driver_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_MobileGetDriver(t *testing.T) {
	t.Parallel()
	base, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx := cserver.SetAuthClaims(base, "user-9", "jti", "")

	type testSuite struct {
		sut   *query
		mockQ *mock_driver_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_driver_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return unauthorized when the context carries no caller", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.MobileGetDriver(base, "org-1")
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetDriverByUserID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.MobileGetDriver(ctx, "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when the caller has no driver record", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetDriverByUserID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.MobileGetDriver(ctx, "org-1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})

	// The lookup key is the token's user id, never a request parameter.
	t.Run("resolve the record by the caller's own user id", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		userID := "user-9"
		s.mockQ.EXPECT().GetDriverByUserID(gomock.Any(), gomock.Any(), driverdb.GetDriverByUserIDParams{
			UserID: &userID, OrgID: "org-1",
		}).Return(&driverdb.Driver{
			ID: "drv-1", OrgID: "org-1", UserID: &userID, Status: driverdb.DriverStatusACTIVATED,
		}, nil)
		// act
		out, err := s.sut.MobileGetDriver(ctx, "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "drv-1", out.ID)
		assert.Equal(t, "user-9", out.UserID)
	})
}

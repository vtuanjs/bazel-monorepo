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
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetDriver(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_driver_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_driver_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetDriverByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.GetDriver(ctx, "drv-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when no row matches", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetDriverByID(gomock.Any(), gomock.Any(), driverdb.GetDriverByIDParams{
			ID: "drv-1", OrgID: "org-1",
		}).Return(nil, nil)
		// act
		out, err := s.sut.GetDriver(ctx, "drv-1", "org-1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})

	t.Run("decode the address and the enum columns when the row is found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		addr := []byte(`{"province":"TP.HCM","street":"1 Nguyen Hue"}`)
		licenseType := driverdb.DriverLicenseTypeFC
		bank := driverdb.DriverBankNameVIETCOMBANK
		s.mockQ.EXPECT().GetDriverByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(&driverdb.Driver{
			ID:          "drv-1",
			OrgID:       "org-1",
			Code:        "DRV/20260727/00001",
			Name:        "Nguyen Van A",
			Address:     &addr,
			LicenseType: &licenseType,
			BankName:    &bank,
			Status:      driverdb.DriverStatusACTIVATED,
		}, nil)
		// act
		out, err := s.sut.GetDriver(ctx, "drv-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "TP.HCM", out.Address.Province)
		assert.Equal(t, "FC", out.LicenseType)
		assert.Equal(t, "VIETCOMBANK", out.BankName)
		assert.Equal(t, "ACTIVATED", out.Status)
	})

	t.Run("leave the address nil when the JSONB column is malformed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — a bad snapshot must not make the driver unreadable
		addr := []byte(`not json`)
		s.mockQ.EXPECT().GetDriverByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&driverdb.Driver{ID: "drv-1", Address: &addr, Status: driverdb.DriverStatusACTIVATED}, nil)
		// act
		out, err := s.sut.GetDriver(ctx, "drv-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Nil(t, out.Address)
	})
}

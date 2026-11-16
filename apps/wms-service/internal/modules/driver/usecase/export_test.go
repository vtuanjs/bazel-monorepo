package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	mock_driver_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/mock"
)

func TestQuery_ExportDrivers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_driver_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_driver_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().ExportDrivers(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.ExportDrivers(ctx, domain.ExportDriversInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return an empty sheet when nothing matches", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().ExportDrivers(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.ExportDrivers(ctx, domain.ExportDriversInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Empty(t, out)
	})

	t.Run("lay the legacy seven columns out in order", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		licenseType := driverdb.DriverLicenseTypeFC
		expiry := time.Date(2027, 3, 9, 0, 0, 0, 0, time.UTC)
		s.mockQ.EXPECT().ExportDrivers(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]driverdb.Driver{{
				ID:                "drv-1",
				Code:              "DRV/20260727/00001",
				Name:              "Nguyen Van A",
				IDCardNo:          "079123456789",
				Phone:             "0900000001",
				LicenseNo:         "LIC-1",
				LicenseType:       &licenseType,
				LicenseExpiryDate: expiry,
				Status:            driverdb.DriverStatusACTIVATED,
			}}, nil)
		// act
		out, err := s.sut.ExportDrivers(ctx, domain.ExportDriversInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, [][]string{{
			"DRV/20260727/00001", "Nguyen Van A", "079123456789", "0900000001", "LIC-1", "FC", "09/03/2027",
		}}, out)
	})

	t.Run("apply the same filters the list applies", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		status := domain.StatusActivated
		dbStatus := driverdb.DriverStatusACTIVATED
		search := "nguyen"
		s.mockQ.EXPECT().ExportDrivers(gomock.Any(), gomock.Any(), driverdb.ExportDriversParams{
			OrgID: "org-1", Status: &dbStatus, Search: &search,
		}).Return(nil, nil)
		// act
		_, err := s.sut.ExportDrivers(ctx, domain.ExportDriversInput{
			OrgID:  "org-1",
			Search: "nguyen",
			Filter: domain.DriverFilter{Status: &status},
		})
		// assert
		assert.NoError(t, err)
	})
}

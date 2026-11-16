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
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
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

func TestQuery_ListDrivers(t *testing.T) {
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

	t.Run("return error when the count query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountDrivers(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(0), errors.New("db down"))
		// act
		out, total, err := s.sut.ListDrivers(ctx, domain.ListDriversInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when the list query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountDrivers(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
		s.mockQ.EXPECT().ListDrivers(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, _, err := s.sut.ListDrivers(ctx, domain.ListDriversInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("omit every optional clause when no filter is supplied", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — nil members make the dynamic query skip those clauses
		s.mockQ.EXPECT().CountDrivers(gomock.Any(), gomock.Any(), driverdb.CountDriversParams{
			OrgID: "org-1",
		}).Return(int64(0), nil)
		s.mockQ.EXPECT().ListDrivers(gomock.Any(), gomock.Any(), driverdb.ListDriversParams{
			OrgID: "org-1", Lmt: 20, Off: 0,
		}).Return(nil, nil)
		// act
		_, _, err := s.sut.ListDrivers(ctx, domain.ListDriversInput{OrgID: "org-1", Limit: 20})
		// assert
		assert.NoError(t, err)
	})

	t.Run("pass every filter through as its sqlc counterpart", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		licenseType := domain.LicenseTypeFC
		status := domain.StatusActivated
		bank := domain.BankName("VIETCOMBANK")
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

		dbLicense := driverdb.DriverLicenseTypeFC
		dbStatus := driverdb.DriverStatusACTIVATED
		dbBank := driverdb.DriverBankNameVIETCOMBANK
		search := "nguyen"

		expected := driverdb.CountDriversParams{
			OrgID:             "org-1",
			LicenseType:       &dbLicense,
			LicenseTypes:      []driverdb.DriverLicenseType{driverdb.DriverLicenseTypeB2},
			Status:            &dbStatus,
			Statuses:          []driverdb.DriverStatus{driverdb.DriverStatusDEACTIVATE},
			BankName:          &dbBank,
			IgnoreIds:         []string{"drv-9"},
			LicenseExpiryFrom: &from,
			LicenseExpiryTo:   &to,
			CreatedFrom:       &from,
			CreatedTo:         &to,
			Search:            &search,
		}
		s.mockQ.EXPECT().CountDrivers(gomock.Any(), gomock.Any(), expected).Return(int64(1), nil)
		s.mockQ.EXPECT().ListDrivers(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]driverdb.Driver{{
				ID: "drv-1", OrgID: "org-1", Name: "Nguyen Van A", Status: driverdb.DriverStatusACTIVATED,
			}}, nil)
		// act
		out, total, err := s.sut.ListDrivers(ctx, domain.ListDriversInput{
			OrgID:  "org-1",
			Search: "nguyen",
			Limit:  20,
			Filter: domain.DriverFilter{
				LicenseType:       &licenseType,
				LicenseTypes:      []domain.LicenseType{domain.LicenseTypeB2},
				Status:            &status,
				Statuses:          []domain.Status{domain.StatusDeactivate},
				BankName:          &bank,
				IgnoreIDs:         []string{"drv-9"},
				LicenseExpiryFrom: &from,
				LicenseExpiryTo:   &to,
				CreatedFrom:       &from,
				CreatedTo:         &to,
			},
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "Nguyen Van A", out[0].Name)
	})

	t.Run("translate page and limit into the SQL offset", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountDrivers(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(50), nil)
		s.mockQ.EXPECT().ListDrivers(gomock.Any(), gomock.Any(), driverdb.ListDriversParams{
			OrgID: "org-1", Lmt: 10, Off: 30,
		}).Return(nil, nil)
		// act
		_, total, err := s.sut.ListDrivers(ctx, domain.ListDriversInput{OrgID: "org-1", Limit: 10, Offset: 30})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(50), total)
	})
}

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

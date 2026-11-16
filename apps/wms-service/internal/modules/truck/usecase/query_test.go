package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
	mock_truck_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetTruck(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_truck_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_truck_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetTruckByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.GetTruck(ctx, "truck-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when no row matches", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — a plain SELECT :one yields (nil, nil) on no rows
		s.mockQ.EXPECT().GetTruckByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetTruck(ctx, "missing", "org-1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})

	t.Run("map the row including its optional enums", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		trailer := truckdb.TrailerTypeCONTAINER40FTTRAILERS
		gps := truckdb.TruckGpsProviderVIETMAP
		tons := 30.0
		s.mockQ.EXPECT().GetTruckByID(gomock.Any(), gomock.Any(), truckdb.GetTruckByIDParams{
			ID: "truck-1", OrgID: "org-1",
		}).Return(&truckdb.Truck{
			ID:            "truck-1",
			OrgID:         "org-1",
			Code:          "TRK/20260727/00001",
			TruckPlate:    "51C-123.45",
			TruckType:     truckdb.TruckTypeTRACTORTRUCKS,
			TrailerType:   &trailer,
			GpsProvider:   &gps,
			CapacityByTon: &tons,
			Status:        truckdb.TruckStatusACTIVATED,
			Version:       3,
		}, nil)
		// act
		out, err := s.sut.GetTruck(ctx, "truck-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "CONTAINER_40_FT_TRAILERS", out.General.TrailerType)
		assert.Equal(t, "VIETMAP", out.General.GPSProvider)
		assert.Equal(t, 30.0, out.Specification.CapacityByTon)
		assert.Equal(t, int32(3), out.Version)
	})

	t.Run("render absent optional columns as zero values", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetTruckByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(&truckdb.Truck{
			ID:         "truck-1",
			TruckPlate: "51C-123.45",
			TruckType:  truckdb.TruckTypeVANTRUCKS,
			Status:     truckdb.TruckStatusDEACTIVATE,
		}, nil)
		// act
		out, err := s.sut.GetTruck(ctx, "truck-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Empty(t, out.General.TrailerType)
		assert.Empty(t, out.General.GPSProvider)
		assert.Zero(t, out.Specification.CapacityByCBM)
		assert.Nil(t, out.General.Driver)
	})
}

func TestQuery_ListTrucks(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_truck_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_truck_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the count query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountTrucks(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(0), errors.New("db down"))
		// act
		out, total, err := s.sut.ListTrucks(ctx, domain.ListTrucksInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when the list query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountTrucks(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
		s.mockQ.EXPECT().ListTrucks(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, _, err := s.sut.ListTrucks(ctx, domain.ListTrucksInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("omit every optional clause when no filter is given", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — nil members make the dynamic query skip those clauses
		s.mockQ.EXPECT().CountTrucks(gomock.Any(), gomock.Any(), truckdb.CountTrucksParams{
			OrgID: "org-1",
		}).Return(int64(0), nil)
		s.mockQ.EXPECT().ListTrucks(gomock.Any(), gomock.Any(), truckdb.ListTrucksParams{
			OrgID: "org-1", Lmt: 20,
		}).Return(nil, nil)
		// act
		_, _, err := s.sut.ListTrucks(ctx, domain.ListTrucksInput{OrgID: "org-1", Limit: 20})
		// assert
		assert.NoError(t, err)
	})

	t.Run("pass the enum filters through as sqlc enums", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		truckType := domain.TypeTractor
		trailer := domain.TrailerContainer40
		status := domain.StatusActivated
		dbType := truckdb.TruckType(truckType)
		dbTrailer := truckdb.TrailerType(trailer)
		dbStatus := truckdb.TruckStatus(status)
		search := "51C"
		expected := truckdb.CountTrucksParams{
			OrgID:       "org-1",
			TruckType:   &dbType,
			TrailerType: &dbTrailer,
			Status:      &dbStatus,
			Search:      &search,
		}
		s.mockQ.EXPECT().CountTrucks(gomock.Any(), gomock.Any(), expected).Return(int64(1), nil)
		s.mockQ.EXPECT().ListTrucks(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]truckdb.Truck{{
				ID:         "truck-1",
				OrgID:      "org-1",
				Code:       "TRK/20260727/00001",
				TruckPlate: "51C-123.45",
				TruckType:  dbType,
				Status:     dbStatus,
			}}, nil)
		// act
		out, total, err := s.sut.ListTrucks(ctx, domain.ListTrucksInput{
			OrgID:  "org-1",
			Search: "51C",
			Filter: domain.TruckFilter{TruckType: &truckType, TrailerType: &trailer, Status: &status},
			Limit:  20,
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "51C-123.45", out[0].General.TruckPlate)
		assert.Equal(t, "TRACTOR_TRUCKS", out[0].General.TruckType)
	})

	t.Run("pass the range and array filters through unchanged", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		min, max := 5.0, 20.0
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		expected := truckdb.CountTrucksParams{
			OrgID:                  "org-1",
			TruckTypes:             []string{"DUMP_TRUCKS"},
			IgnoreIds:              []string{"truck-9"},
			CapacityMin:            &min,
			CapacityMax:            &max,
			CbmMin:                 &min,
			CbmMax:                 &max,
			RegistrationExpiryFrom: &from,
			InsuranceExpiryFrom:    &from,
			BankExpiryFrom:         &from,
			CreatedFrom:            &from,
		}
		s.mockQ.EXPECT().CountTrucks(gomock.Any(), gomock.Any(), expected).Return(int64(0), nil)
		s.mockQ.EXPECT().ListTrucks(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		_, _, err := s.sut.ListTrucks(ctx, domain.ListTrucksInput{
			OrgID: "org-1",
			Filter: domain.TruckFilter{
				TruckTypes:             []string{"DUMP_TRUCKS"},
				IgnoreIDs:              []string{"truck-9"},
				CapacityMin:            &min,
				CapacityMax:            &max,
				CBMMin:                 &min,
				CBMMax:                 &max,
				RegistrationExpiryFrom: &from,
				InsuranceExpiryFrom:    &from,
				BankExpiryFrom:         &from,
				CreatedFrom:            &from,
			},
		})
		// assert
		assert.NoError(t, err)
	})
}

func TestQuery_AllTrucks(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_truck_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_truck_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllTrucks(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.AllTrucks(ctx, domain.AllTrucksInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return an empty slice when nothing matches", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllTrucks(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.AllTrucks(ctx, domain.AllTrucksInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Empty(t, out)
	})

	t.Run("apply only the equality filters and drop the empty search", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		status := domain.StatusActivated
		dbStatus := truckdb.TruckStatus(status)
		s.mockQ.EXPECT().AllTrucks(gomock.Any(), gomock.Any(), truckdb.AllTrucksParams{
			OrgID:     "org-1",
			Status:    &dbStatus,
			IgnoreIds: []string{"truck-9"},
			Search:    nil,
		}).Return([]truckdb.Truck{
			{ID: "truck-1", TruckPlate: "51C-1", TruckType: truckdb.TruckTypeDRYBOXTRUCKS, Status: dbStatus},
			{ID: "truck-2", TruckPlate: "51C-2", TruckType: truckdb.TruckTypeDRYBOXTRUCKS, Status: dbStatus},
		}, nil)
		// act
		out, err := s.sut.AllTrucks(ctx, domain.AllTrucksInput{
			OrgID:  "org-1",
			Filter: domain.TruckFilter{Status: &status, IgnoreIDs: []string{"truck-9"}},
		})
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 2)
	})
}

func TestQuery_GetTrucksByCodes(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_truck_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_truck_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return nothing without touching the database when no code is given", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.GetTrucksByCodes(ctx, "org-1", nil)
		// assert
		assert.NoError(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetTrucksByCodes(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.GetTrucksByCodes(ctx, "org-1", []string{"TRK-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("resolve the requested codes", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetTrucksByCodes(gomock.Any(), gomock.Any(), truckdb.GetTrucksByCodesParams{
			OrgID: "org-1", Codes: []string{"TRK-1", "TRK-2"},
		}).Return([]truckdb.Truck{
			{ID: "truck-1", Code: "TRK-1", TruckPlate: "51C-1", TruckType: truckdb.TruckTypeDUMPTRUCKS, Status: truckdb.TruckStatusACTIVATED},
		}, nil)
		// act
		out, err := s.sut.GetTrucksByCodes(ctx, "org-1", []string{"TRK-1", "TRK-2"})
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "TRK-1", out[0].Code)
	})
}

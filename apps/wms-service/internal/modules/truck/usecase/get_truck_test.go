package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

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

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
)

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

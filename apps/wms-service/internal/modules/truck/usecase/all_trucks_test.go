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
)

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

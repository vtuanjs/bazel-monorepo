package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	counterdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/domain"
	mock_counter_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/domain/mock"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	mock_warehouse_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain/mock"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	mock_warehouse_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/mock"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// The handler runs on the real usecases; only the repositories, the sqlc
// querier and the counter repository are mocked. ctx carries a stub tx so
// getDB never touches a pool.

const testOrgID = "org-1"

type testSuite struct {
	sut         *Handler
	mockZones   *mock_warehouse_domain.MockWarehouseZoneRepository
	mockLocs    *mock_warehouse_domain.MockWarehouseLocationRepository
	mockQ       *mock_warehouse_repo.MockQuerier
	mockCounter *mock_counter_domain.MockCounterRepository
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	zones := mock_warehouse_domain.NewMockWarehouseZoneRepository(ctrl)
	locs := mock_warehouse_domain.NewMockWarehouseLocationRepository(ctrl)
	q := mock_warehouse_repo.NewMockQuerier(ctrl)
	counter := mock_counter_domain.NewMockCounterRepository(ctrl)
	h := NewHandler(
		usecase.NewCommand(nil, zones, locs, counterusecase.NewCommand(nil, counter)),
		usecase.NewQuery(nil, q),
	)
	return &testSuite{sut: h, mockZones: zones, mockLocs: locs, mockQ: q, mockCounter: counter}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return testutil.StubTxCtx(cserver.SetOrgContext(ctx, testOrgID, "ORG_CODE", []string{}))
}

func zoneFixture() *domain.WarehouseZone {
	return &domain.WarehouseZone{ID: "wz-1", OrgID: testOrgID, Name: "Zone A", Code: "WZ/20260101/00001", TotalRows: 2, TotalColumns: 3, TotalLevels: 4}
}

func locationFixture() *domain.WarehouseLocation {
	return &domain.WarehouseLocation{ID: "wl-1", OrgID: testOrgID, WarehouseZoneID: "wz-1", Name: "Loc A", Code: "WL/20260101/00001", RowNo: 1, ColumnNo: 2, LevelNo: 3}
}

var errDB = errors.New("db down")

func TestHandler_AllWarehouses(t *testing.T) {
	t.Parallel()
	h := newSuite(gomock.NewController(t)).sut

	t.Run("return single warehouse from org context", func(t *testing.T) {
		// arrange
		ctx := cserver.SetOrgContext(context.Background(), "org-123", "ORG_CODE", []string{})
		// act
		resp, err := h.AllWarehouses(ctx, connect.NewRequest(&wmsv1.AllWarehousesRequest{}))
		// assert
		require.NoError(t, err)
		require.Len(t, resp.Msg.Warehouses, 1)
		wh := resp.Msg.Warehouses[0]
		assert.Equal(t, "org-123", wh.Id)
		assert.Equal(t, "ORG_CODE", wh.Code)
		assert.Equal(t, "ORG_CODE", wh.Name)
	})

	t.Run("return empty org info when context has no org claims", func(t *testing.T) {
		// act
		resp, err := h.AllWarehouses(context.Background(), connect.NewRequest(&wmsv1.AllWarehousesRequest{}))
		// assert
		require.NoError(t, err)
		require.Len(t, resp.Msg.Warehouses, 1)
		assert.Equal(t, "", resp.Msg.Warehouses[0].Id)
		assert.Equal(t, "", resp.Msg.Warehouses[0].Code)
	})
}

// ── WarehouseZoneService ──────────────────────────────────────────────────────

func TestHandler_CreateWarehouseZone(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.CreateWarehouseZoneRequest{Name: "Zone A", TotalRows: 2, TotalColumns: 3, TotalLevels: 4})

	t.Run("return internal error when the counter fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockCounter.EXPECT().NextCounter(gomock.Any(), gomock.Any(), testOrgID, "WZ").Return(counterdomain.Counter{}, errDB)
		// act
		resp, err := s.sut.CreateWarehouseZone(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return already exists when the zone is a duplicate", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockCounter.EXPECT().NextCounter(gomock.Any(), gomock.Any(), testOrgID, "WZ").
			Return(counterdomain.Counter{Name: "WZ", CurrentVal: 1}, nil)
		s.mockZones.EXPECT().InsertWarehouseZone(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("WAREHOUSE_ZONE_EXISTS", "duplicate", nil))
		// act
		resp, err := s.sut.CreateWarehouseZone(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return zone when creation succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockCounter.EXPECT().NextCounter(gomock.Any(), gomock.Any(), testOrgID, "WZ").
			Return(counterdomain.Counter{Name: "WZ", CurrentVal: 1}, nil)
		s.mockZones.EXPECT().InsertWarehouseZone(gomock.Any(), gomock.Any()).Return(zoneFixture(), nil)
		// act
		resp, err := s.sut.CreateWarehouseZone(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "wz-1", resp.Msg.WarehouseZone.Id)
		assert.Equal(t, "Zone A", resp.Msg.WarehouseZone.Name)
		assert.Equal(t, int32(2), resp.Msg.WarehouseZone.TotalRows)
		assert.Equal(t, int32(3), resp.Msg.WarehouseZone.TotalColumns)
		assert.Equal(t, int32(4), resp.Msg.WarehouseZone.TotalLevels)
	})
}

func TestHandler_UpdateWarehouseZone(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.UpdateWarehouseZoneRequest{Id: "wz-1", Name: "Zone B", Version: 1})

	t.Run("return not found when the zone does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockZones.EXPECT().RetryUpdateWarehouseZone(gomock.Any(), "wz-1", testOrgID, gomock.Any()).
			Return(nil, errs.NewNotFoundError("WAREHOUSE_ZONE_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.UpdateWarehouseZone(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return updated zone when update succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockZones.EXPECT().RetryUpdateWarehouseZone(gomock.Any(), "wz-1", testOrgID, gomock.Any()).
			DoAndReturn(func(_ context.Context, _, _ string, fn func(*domain.WarehouseZone) error) (*domain.WarehouseZone, error) {
				wz := zoneFixture()
				return wz, fn(wz)
			})
		// act
		resp, err := s.sut.UpdateWarehouseZone(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "wz-1", resp.Msg.WarehouseZone.Id)
		assert.Equal(t, "Zone B", resp.Msg.WarehouseZone.Name)
	})
}

func TestHandler_DeleteWarehouseZone(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.DeleteWarehouseZoneRequest{Id: "wz-1", Version: 1})

	t.Run("return not found when the zone does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockZones.EXPECT().RetryUpdateWarehouseZone(gomock.Any(), "wz-1", testOrgID, gomock.Any()).
			Return(nil, errs.NewNotFoundError("WAREHOUSE_ZONE_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.DeleteWarehouseZone(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return success when deletion succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockZones.EXPECT().RetryUpdateWarehouseZone(gomock.Any(), "wz-1", testOrgID, gomock.Any()).
			Return(zoneFixture(), nil)
		// act
		resp, err := s.sut.DeleteWarehouseZone(ctx, req)
		// assert
		require.NoError(t, err)
		assert.True(t, resp.Msg.Success)
	})
}

func TestHandler_GetWarehouseZone(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.GetWarehouseZoneRequest{Id: "wz-1"})
	params := warehousedb.GetWarehouseZoneByIDParams{ID: "wz-1", OrgID: testOrgID}

	t.Run("return not found when the zone does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetWarehouseZoneByID(gomock.Any(), gomock.Any(), params).Return(nil, nil)
		// act
		resp, err := s.sut.GetWarehouseZone(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return zone when it exists", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		remark := "cold"
		s.mockQ.EXPECT().GetWarehouseZoneByID(gomock.Any(), gomock.Any(), params).
			Return(&warehousedb.WarehouseZone{ID: "wz-1", OrgID: testOrgID, Name: "Zone A", Code: "WZ1", Remark: &remark}, nil)
		// act
		resp, err := s.sut.GetWarehouseZone(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "wz-1", resp.Msg.WarehouseZone.Id)
		assert.Equal(t, "WZ1", resp.Msg.WarehouseZone.Code)
		assert.Equal(t, "cold", resp.Msg.WarehouseZone.Remark)
	})
}

func TestHandler_ListWarehouseZones(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return internal error when count fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().CountWarehouseZones(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errDB)
		// act
		resp, err := s.sut.ListWarehouseZones(ctx, connect.NewRequest(&wmsv1.ListWarehouseZonesRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return page of zones using requested paging", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().CountWarehouseZones(gomock.Any(), gomock.Any(), warehousedb.CountWarehouseZonesParams{OrgID: testOrgID}).
			Return(int64(7), nil)
		s.mockQ.EXPECT().ListWarehouseZones(gomock.Any(), gomock.Any(), warehousedb.ListWarehouseZonesParams{OrgID: testOrgID, Lmt: 5, Off: 5}).
			Return([]warehousedb.WarehouseZone{{ID: "wz-1"}, {ID: "wz-2"}}, nil)
		req := connect.NewRequest(&wmsv1.ListWarehouseZonesRequest{Input: &wmsv1.ListInput{Page: 2, Limit: 5}})
		// act
		resp, err := s.sut.ListWarehouseZones(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, int32(7), resp.Msg.Total)
		require.Len(t, resp.Msg.WarehouseZones, 2)
		assert.Equal(t, "wz-2", resp.Msg.WarehouseZones[1].Id)
	})
}

func TestHandler_ExportWarehouseZones(t *testing.T) {
	t.Parallel()
	s := newSuite(gomock.NewController(t))
	// act
	resp, err := s.sut.ExportWarehouseZones(newCtx(t), connect.NewRequest(&wmsv1.ExportWarehouseZonesRequest{}))
	// assert
	require.NoError(t, err)
	assert.NotNil(t, resp.Msg)
}

// ── WarehouseLocationService ──────────────────────────────────────────────────

func TestHandler_CreateWarehouseLocation(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.CreateWarehouseLocationRequest{WarehouseZoneId: "wz-1", Name: "Loc A", RowNo: 1, ColumnNo: 2, LevelNo: 3})

	t.Run("return internal error when the counter fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockCounter.EXPECT().NextCounter(gomock.Any(), gomock.Any(), testOrgID, "WL").Return(counterdomain.Counter{}, errDB)
		// act
		resp, err := s.sut.CreateWarehouseLocation(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return location when creation succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockCounter.EXPECT().NextCounter(gomock.Any(), gomock.Any(), testOrgID, "WL").
			Return(counterdomain.Counter{Name: "WL", CurrentVal: 1}, nil)
		s.mockLocs.EXPECT().InsertWarehouseLocation(gomock.Any(), gomock.Any()).Return(locationFixture(), nil)
		// act
		resp, err := s.sut.CreateWarehouseLocation(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "wl-1", resp.Msg.WarehouseLocation.Id)
		assert.Equal(t, "wz-1", resp.Msg.WarehouseLocation.WarehouseZoneId)
		assert.Equal(t, int32(1), resp.Msg.WarehouseLocation.RowNo)
		assert.Equal(t, int32(2), resp.Msg.WarehouseLocation.ColumnNo)
		assert.Equal(t, int32(3), resp.Msg.WarehouseLocation.LevelNo)
	})
}

func TestHandler_UpdateWarehouseLocation(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.UpdateWarehouseLocationRequest{Id: "wl-1", Name: "Loc B", RowNo: 1, ColumnNo: 2, LevelNo: 3, Version: 1})

	t.Run("return not found when the location does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockLocs.EXPECT().RetryUpdateWarehouseLocation(gomock.Any(), "wl-1", testOrgID, gomock.Any()).
			Return(nil, errs.NewNotFoundError("WAREHOUSE_LOCATION_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.UpdateWarehouseLocation(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return updated location when update succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockLocs.EXPECT().RetryUpdateWarehouseLocation(gomock.Any(), "wl-1", testOrgID, gomock.Any()).
			DoAndReturn(func(_ context.Context, _, _ string, fn func(*domain.WarehouseLocation) error) (*domain.WarehouseLocation, error) {
				wl := locationFixture()
				return wl, fn(wl)
			})
		// act
		resp, err := s.sut.UpdateWarehouseLocation(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "wl-1", resp.Msg.WarehouseLocation.Id)
		assert.Equal(t, "Loc B", resp.Msg.WarehouseLocation.Name)
	})
}

func TestHandler_DeleteWarehouseLocation(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.DeleteWarehouseLocationRequest{Id: "wl-1", Version: 1})

	t.Run("return not found when the location does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockLocs.EXPECT().RetryUpdateWarehouseLocation(gomock.Any(), "wl-1", testOrgID, gomock.Any()).
			Return(nil, errs.NewNotFoundError("WAREHOUSE_LOCATION_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.DeleteWarehouseLocation(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return success when deletion succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockLocs.EXPECT().RetryUpdateWarehouseLocation(gomock.Any(), "wl-1", testOrgID, gomock.Any()).
			Return(locationFixture(), nil)
		// act
		resp, err := s.sut.DeleteWarehouseLocation(ctx, req)
		// assert
		require.NoError(t, err)
		assert.True(t, resp.Msg.Success)
	})
}

func TestHandler_GetWarehouseLocation(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&wmsv1.GetWarehouseLocationRequest{Id: "wl-1"})
	params := warehousedb.GetWarehouseLocationByIDParams{ID: "wl-1", OrgID: testOrgID}

	t.Run("return not found when the location does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetWarehouseLocationByID(gomock.Any(), gomock.Any(), params).Return(nil, nil)
		// act
		resp, err := s.sut.GetWarehouseLocation(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return location when it exists", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetWarehouseLocationByID(gomock.Any(), gomock.Any(), params).
			Return(&warehousedb.WarehouseLocation{ID: "wl-1", OrgID: testOrgID, WarehouseZoneID: "wz-1", Name: "Loc A", Code: "WL1"}, nil)
		// act
		resp, err := s.sut.GetWarehouseLocation(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "wl-1", resp.Msg.WarehouseLocation.Id)
		assert.Equal(t, "wz-1", resp.Msg.WarehouseLocation.WarehouseZoneId)
		assert.Equal(t, "WL1", resp.Msg.WarehouseLocation.Code)
	})
}

func TestHandler_ListWarehouseLocations(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return internal error when count fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().CountWarehouseLocations(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errDB)
		// act
		resp, err := s.sut.ListWarehouseLocations(ctx, connect.NewRequest(&wmsv1.ListWarehouseLocationsRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return page of locations filtered by zone", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		zoneID := "wz-1"
		s.mockQ.EXPECT().CountWarehouseLocations(gomock.Any(), gomock.Any(),
			warehousedb.CountWarehouseLocationsParams{OrgID: testOrgID, WarehouseZoneID: &zoneID}).Return(int64(1), nil)
		s.mockQ.EXPECT().ListWarehouseLocations(gomock.Any(), gomock.Any(),
			warehousedb.ListWarehouseLocationsParams{OrgID: testOrgID, WarehouseZoneID: &zoneID, Lmt: 20, Off: 0}).
			Return([]warehousedb.WarehouseLocation{{ID: "wl-1", WarehouseZoneID: zoneID}}, nil)
		req := connect.NewRequest(&wmsv1.ListWarehouseLocationsRequest{WarehouseZoneId: zoneID})
		// act
		resp, err := s.sut.ListWarehouseLocations(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, int32(1), resp.Msg.Total)
		require.Len(t, resp.Msg.WarehouseLocations, 1)
		assert.Equal(t, "wl-1", resp.Msg.WarehouseLocations[0].Id)
	})
}

func TestHandler_ExportWarehouseLocations(t *testing.T) {
	t.Parallel()
	s := newSuite(gomock.NewController(t))
	// act
	resp, err := s.sut.ExportWarehouseLocations(newCtx(t), connect.NewRequest(&wmsv1.ExportWarehouseLocationsRequest{}))
	// assert
	require.NoError(t, err)
	assert.NotNil(t, resp.Msg)
}

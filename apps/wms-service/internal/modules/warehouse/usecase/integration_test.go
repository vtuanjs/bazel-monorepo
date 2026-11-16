//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehouserepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type WarehouseSuite struct {
	testutil.DBSuite
	cmd    *Command
	qry    *Query
	orgID  string
	zoneID string
}

func TestWarehouseSuite(t *testing.T) {
	suite.Run(t, new(WarehouseSuite))
}

func (s *WarehouseSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *WarehouseSuite) SetupTest() {
	s.DBSuite.SetupTest()

	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE warehouse_locations CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE warehouse_zones CASCADE`)
	s.Require().NoError(err)

	s.orgID = "org-wh-integ-1"
	s.zoneID = "zone-wh-integ-1"

	cRepo := counterrepo.NewPostgres(s.Pool)
	cCmd := counterusecase.NewCommand(s.Pool, cRepo)

	zoneRepo := warehouserepo.NewZonePostgres(s.Pool)
	locRepo := warehouserepo.NewLocationPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, zoneRepo, locRepo, cCmd)
	s.qry = NewQuery(s.Pool, warehousedb.New())
}

func (s *WarehouseSuite) TestCreateZone_Success() {
	in := domain.CreateWarehouseZoneInput{
		OrgID:        s.orgID,
		Name:         "Zone A",
		Remark:       "Test zone",
		TotalRows:    5,
		TotalColumns: 3,
		TotalLevels:  2,
	}

	out, err := s.cmd.CreateWarehouseZone(s.Ctx, in)

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.ID)
	s.NotEmpty(out.Code)
	s.Equal(in.Name, out.Name)
	s.Equal(in.TotalRows, out.TotalRows)
}

func (s *WarehouseSuite) TestCreateZone_SetsZoneID() {
	out, err := s.cmd.CreateWarehouseZone(s.Ctx, domain.CreateWarehouseZoneInput{
		OrgID: s.orgID,
		Name:  "Zone B",
	})
	s.Require().NoError(err)
	s.zoneID = out.ID
}

func (s *WarehouseSuite) TestGetZone_NotFound() {
	_, err := s.qry.GetWarehouseZone(s.Ctx, "nonexistent-id", s.orgID)
	s.True(errs.IsNotFoundError(err))
}

func (s *WarehouseSuite) TestUpdateZone_Success() {
	created, err := s.cmd.CreateWarehouseZone(s.Ctx, domain.CreateWarehouseZoneInput{
		OrgID: s.orgID,
		Name:  "Before Update",
	})
	s.Require().NoError(err)

	out, err := s.cmd.UpdateWarehouseZone(s.Ctx, domain.UpdateWarehouseZoneInput{
		ID:           created.ID,
		OrgID:        s.orgID,
		Name:         "After Update",
		TotalRows:    10,
		TotalColumns: 5,
		TotalLevels:  3,
		Version:      1,
	})

	s.Require().NoError(err)
	s.Equal("After Update", out.Name)
	s.Equal(int32(10), out.TotalRows)
}

func (s *WarehouseSuite) TestDeleteZone_Success() {
	created, err := s.cmd.CreateWarehouseZone(s.Ctx, domain.CreateWarehouseZoneInput{
		OrgID: s.orgID,
		Name:  "To Delete",
	})
	s.Require().NoError(err)

	err = s.cmd.DeleteWarehouseZone(s.Ctx, domain.DeleteWarehouseZoneInput{
		ID:      created.ID,
		OrgID:   s.orgID,
		Version: 1,
	})
	s.Require().NoError(err)

	_, err = s.qry.GetWarehouseZone(s.Ctx, created.ID, s.orgID)
	s.True(errs.IsNotFoundError(err))
}

func (s *WarehouseSuite) TestCreateLocation_Success() {
	zone, err := s.cmd.CreateWarehouseZone(s.Ctx, domain.CreateWarehouseZoneInput{
		OrgID: s.orgID,
		Name:  "Zone for Loc",
	})
	s.Require().NoError(err)

	in := domain.CreateWarehouseLocationInput{
		OrgID:           s.orgID,
		WarehouseZoneID: zone.ID,
		Name:            "Location A1",
		RowNo:           1,
		ColumnNo:        1,
		LevelNo:         1,
		Remark:          "Test remark",
	}

	out, err := s.cmd.CreateWarehouseLocation(s.Ctx, in)

	s.Require().NoError(err)
	s.NotEmpty(out.ID)
	s.NotEmpty(out.Code)
	s.Equal(in.Name, out.Name)
	s.Equal(zone.ID, out.WarehouseZoneID)
}

func (s *WarehouseSuite) TestGetLocation_NotFound() {
	_, err := s.qry.GetWarehouseLocation(s.Ctx, "nonexistent-id", s.orgID)
	s.True(errs.IsNotFoundError(err))
}

func (s *WarehouseSuite) TestDeleteLocation_Success() {
	zone, err := s.cmd.CreateWarehouseZone(s.Ctx, domain.CreateWarehouseZoneInput{
		OrgID: s.orgID,
		Name:  "Zone for Del",
	})
	s.Require().NoError(err)

	created, err := s.cmd.CreateWarehouseLocation(s.Ctx, domain.CreateWarehouseLocationInput{
		OrgID:           s.orgID,
		WarehouseZoneID: zone.ID,
		Name:            "To Delete",
		RowNo:           1, ColumnNo: 1, LevelNo: 1,
	})
	s.Require().NoError(err)

	err = s.cmd.DeleteWarehouseLocation(s.Ctx, domain.DeleteWarehouseLocationInput{
		ID:      created.ID,
		OrgID:   s.orgID,
		Version: 1,
	})
	s.Require().NoError(err)

	_, err = s.qry.GetWarehouseLocation(s.Ctx, created.ID, s.orgID)
	s.True(errs.IsNotFoundError(err))

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM warehouse_locations WHERE id = $1`, created.ID,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)
}

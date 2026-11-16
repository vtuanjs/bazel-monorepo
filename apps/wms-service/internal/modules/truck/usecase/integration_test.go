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
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-truck-test"

type TruckSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestTruckSuite(t *testing.T) {
	suite.Run(t, new(TruckSuite))
}

func (s *TruckSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *TruckSuite) SetupTest() {
	s.DBSuite.SetupTest()

	for _, tbl := range []string{"trucks", "counters"} {
		_, err := s.Tx.Exec(s.Ctx, `TRUNCATE `+tbl+` CASCADE`)
		s.Require().NoError(err)
	}

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	s.cmd = NewCommand(s.Pool, truckrepo.NewPostgres(s.Pool), counterCmd)
	s.qry = NewQuery(s.Pool, truckdb.New())
}

func (s *TruckSuite) newInput(plate string) domain.CreateTruckInput {
	tons, cbm := 15.0, 40.0
	brand := "Hino"
	trailer := domain.TrailerContainer40
	gps := domain.GPSVietmap
	party := "Wareflex Logistics"
	manufactured := time.Now().AddDate(-3, 0, 0)
	expiry := time.Now().AddDate(1, 0, 0)

	return domain.CreateTruckInput{
		OrgID: testOrgID,
		General: domain.General{
			TruckPlate:             plate,
			TruckType:              domain.TypeTractor,
			TrailerType:            &trailer,
			Brand:                  &brand,
			GPSProvider:            &gps,
			ManufactureDate:        &manufactured,
			RegistrationExpiryDate: &expiry,
		},
		Specification: domain.Specification{CapacityByTon: &tons, CapacityByCBM: &cbm},
		Additional:    domain.Additional{OperationParty: &party},
	}
}

func (s *TruckSuite) TestCreateTruck_PersistsRowWithMintedCode() {
	out, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-111.11"))

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.ID)
	s.Contains(out.Code, "TRK")
	s.Equal("ACTIVATED", out.Status)

	var plate, status, code, createdBy string
	var capacity float64
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT truck_plate, status::text, code, created_by_id, capacity_by_ton FROM trucks WHERE id = $1`, out.ID,
	).Scan(&plate, &status, &code, &createdBy, &capacity))
	s.Equal("51C-111.11", plate)
	s.Equal("ACTIVATED", status)
	s.Equal(out.Code, code)
	s.Equal("actor-id", createdBy)
	s.Equal(15.0, capacity)
}

func (s *TruckSuite) TestCreateTruck_RejectsDuplicatePlate() {
	_, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-222.22"))
	s.Require().NoError(err)

	_, err = s.cmd.CreateTruck(s.Ctx, s.newInput("51C-222.22"))

	s.Require().Error(err)
	s.True(errs.IsDuplicateError(err))
}

func (s *TruckSuite) TestCreateTruck_RejectsFutureManufactureDate() {
	in := s.newInput("51C-333.33")
	future := time.Now().AddDate(0, 0, 2)
	in.General.ManufactureDate = &future

	out, err := s.cmd.CreateTruck(s.Ctx, in)

	s.Require().Error(err)
	s.Nil(out)
	s.True(errs.IsValidationError(err))
}

func (s *TruckSuite) TestUpdateTruck_WritesNewValuesAndBumpsVersion() {
	created, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-444.44"))
	s.Require().NoError(err)

	tons := 25.0
	updated, err := s.cmd.UpdateTruck(s.Ctx, domain.UpdateTruckInput{
		ID:            created.ID,
		OrgID:         testOrgID,
		General:       domain.General{TruckPlate: "51C-444.45", TruckType: domain.TypeDump},
		Specification: domain.Specification{CapacityByTon: &tons},
		Status:        domain.StatusDeactivate,
		Version:       created.Version,
	})

	s.Require().NoError(err)
	s.Equal(created.Version+1, updated.Version)

	var plate, truckType, status, updatedBy string
	var capacity float64
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT truck_plate, truck_type::text, status::text, updated_by_id, capacity_by_ton FROM trucks WHERE id = $1`, created.ID,
	).Scan(&plate, &truckType, &status, &updatedBy, &capacity))
	s.Equal("51C-444.45", plate)
	s.Equal("DUMP_TRUCKS", truckType)
	s.Equal("DEACTIVATE", status)
	s.Equal("actor-id", updatedBy)
	s.Equal(25.0, capacity)
}

func (s *TruckSuite) TestUpdateTruck_NotFound() {
	out, err := s.cmd.UpdateTruck(s.Ctx, domain.UpdateTruckInput{
		ID:      "missing-id",
		OrgID:   testOrgID,
		General: domain.General{TruckPlate: "51C-000.00", TruckType: domain.TypeVan},
	})

	s.Require().Error(err)
	s.Nil(out)
	s.True(errs.IsNotFoundError(err))
}

func (s *TruckSuite) TestDeleteTruck_SoftDeletesAndHidesFromReads() {
	created, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-555.55"))
	s.Require().NoError(err)

	s.Require().NoError(s.cmd.DeleteTruck(s.Ctx, domain.DeleteTruckInput{
		ID:      created.ID,
		OrgID:   testOrgID,
		Version: created.Version,
	}))

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM trucks WHERE id = $1`, created.ID,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)

	got, err := s.qry.GetTruck(s.Ctx, created.ID, testOrgID)
	s.Require().Error(err)
	s.Nil(got)
}

func (s *TruckSuite) TestDeleteTruck_FreesThePlateForReuse() {
	created, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-666.66"))
	s.Require().NoError(err)
	s.Require().NoError(s.cmd.DeleteTruck(s.Ctx, domain.DeleteTruckInput{
		ID: created.ID, OrgID: testOrgID, Version: created.Version,
	}))

	// The unique index is partial (WHERE deleted_at IS NULL).
	again, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-666.66"))

	s.Require().NoError(err)
	s.NotEqual(created.ID, again.ID)
}

func (s *TruckSuite) TestGetTruck_ReturnsTheStoredAggregate() {
	created, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-777.77"))
	s.Require().NoError(err)

	got, err := s.qry.GetTruck(s.Ctx, created.ID, testOrgID)

	s.Require().NoError(err)
	s.Equal(created.ID, got.ID)
	s.Equal("51C-777.77", got.General.TruckPlate)
	s.Equal("CONTAINER_40_FT_TRAILERS", got.General.TrailerType)
	s.Equal("VIETMAP", got.General.GPSProvider)
	s.Equal("Wareflex Logistics", got.Additional.OperationParty)
}

func (s *TruckSuite) TestGetTruck_NotFound() {
	got, err := s.qry.GetTruck(s.Ctx, "missing-id", testOrgID)

	s.Require().Error(err)
	s.Nil(got)
}

func (s *TruckSuite) TestListTrucks_PaginatesAndCountsWithTheSameFilters() {
	for _, plate := range []string{"51C-001.01", "51C-002.02", "51C-003.03"} {
		_, err := s.cmd.CreateTruck(s.Ctx, s.newInput(plate))
		s.Require().NoError(err)
	}

	list, total, err := s.qry.ListTrucks(s.Ctx, domain.ListTrucksInput{
		OrgID: testOrgID, Limit: 2, Offset: 0,
	})

	s.Require().NoError(err)
	s.Equal(int32(3), total)
	s.Len(list, 2)
}

func (s *TruckSuite) TestListTrucks_FiltersByTypeAndCapacityRange() {
	small := s.newInput("51C-010.10")
	tons := 5.0
	small.General.TruckType = domain.TypeVan
	small.Specification.CapacityByTon = &tons
	_, err := s.cmd.CreateTruck(s.Ctx, small)
	s.Require().NoError(err)

	_, err = s.cmd.CreateTruck(s.Ctx, s.newInput("51C-011.11")) // TRACTOR, 15t
	s.Require().NoError(err)

	truckType := domain.TypeTractor
	min := 10.0
	list, total, err := s.qry.ListTrucks(s.Ctx, domain.ListTrucksInput{
		OrgID:  testOrgID,
		Filter: domain.TruckFilter{TruckType: &truckType, CapacityMin: &min},
		Limit:  10,
	})

	s.Require().NoError(err)
	s.Equal(int32(1), total)
	s.Require().Len(list, 1)
	s.Equal("51C-011.11", list[0].General.TruckPlate)
}

func (s *TruckSuite) TestListTrucks_SearchesPlateAndOperationParty() {
	_, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-020.20"))
	s.Require().NoError(err)
	_, err = s.cmd.CreateTruck(s.Ctx, s.newInput("29A-030.30"))
	s.Require().NoError(err)

	list, total, err := s.qry.ListTrucks(s.Ctx, domain.ListTrucksInput{
		OrgID: testOrgID, Search: "29A", Limit: 10,
	})

	s.Require().NoError(err)
	s.Equal(int32(1), total)
	s.Require().Len(list, 1)
	s.Equal("29A-030.30", list[0].General.TruckPlate)
}

func (s *TruckSuite) TestListTrucks_ExcludesIgnoredIDs() {
	first, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-040.40"))
	s.Require().NoError(err)
	_, err = s.cmd.CreateTruck(s.Ctx, s.newInput("51C-041.41"))
	s.Require().NoError(err)

	list, total, err := s.qry.ListTrucks(s.Ctx, domain.ListTrucksInput{
		OrgID:  testOrgID,
		Filter: domain.TruckFilter{IgnoreIDs: []string{first.ID}},
		Limit:  10,
	})

	s.Require().NoError(err)
	s.Equal(int32(1), total)
	s.Require().Len(list, 1)
	s.NotEqual(first.ID, list[0].ID)
}

func (s *TruckSuite) TestAllTrucks_ReturnsEveryMatchUnpaged() {
	for _, plate := range []string{"51C-050.50", "51C-051.51", "51C-052.52"} {
		_, err := s.cmd.CreateTruck(s.Ctx, s.newInput(plate))
		s.Require().NoError(err)
	}

	list, err := s.qry.AllTrucks(s.Ctx, domain.AllTrucksInput{OrgID: testOrgID})

	s.Require().NoError(err)
	s.Len(list, 3)
}

func (s *TruckSuite) TestGetTrucksByCodes_SkipsDeactivatedTrucks() {
	active, err := s.cmd.CreateTruck(s.Ctx, s.newInput("51C-060.60"))
	s.Require().NoError(err)

	inactiveIn := s.newInput("51C-061.61")
	inactiveIn.Status = domain.StatusDeactivate
	inactive, err := s.cmd.CreateTruck(s.Ctx, inactiveIn)
	s.Require().NoError(err)

	list, err := s.qry.GetTrucksByCodes(s.Ctx, testOrgID, []string{active.Code, inactive.Code})

	s.Require().NoError(err)
	s.Require().Len(list, 1)
	s.Equal(active.Code, list[0].Code)
}
